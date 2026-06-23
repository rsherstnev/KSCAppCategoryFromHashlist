#!/usr/bin/env python3

import argparse
import base64
import hashlib
import os
import re
import requests
import sys

from getpass import getpass
from urllib3 import disable_warnings, exceptions


SHA256_HASH_REGEX = re.compile(r'[0-9a-fA-F]{64}')


def validate_hash(hash_value):
    if SHA256_HASH_REGEX.fullmatch(hash_value):
        return hash_value
    print(f'[ERROR] Хеш "{hash_value}" не соответствует формату SHA-256 и будет пропущен при обработке программой!')
    return None


def load_hashes_from_file(hash_file_path):
    hashes = []
    print(f'Считывание файла {os.path.abspath(hash_file_path)}...')
    with open(hash_file_path, 'r', encoding='utf-8') as hash_file:
        for line in hash_file:
            hash_value = line.rstrip()
            if not hash_value:
                continue
            validated = validate_hash(hash_value)
            if validated:
                hashes.append(validated)
    return hashes


def compute_sha256(file_path):
    print(f'Вычисление SHA-256 для файла {os.path.abspath(file_path)}...')
    sha256 = hashlib.sha256()
    with open(file_path, 'rb') as file:
        for chunk in iter(lambda: file.read(8192), b''):
            sha256.update(chunk)
    return sha256.hexdigest()


def load_hashes(hash_file_path, single_hash, files_to_hash=None):
    hashes = []
    if hash_file_path:
        try:
            hashes.extend(load_hashes_from_file(hash_file_path))
        except Exception as error:
            print('[ERROR] Произошла ошибка!')
            print(error)
            sys.exit(1)
    if single_hash:
        validated = validate_hash(single_hash)
        if validated:
            hashes.append(validated)
    if files_to_hash:
        for file_path in files_to_hash:
            try:
                hashes.append(compute_sha256(file_path))
            except Exception as error:
                print('[ERROR] Произошла ошибка!')
                print(error)
                sys.exit(1)
    if not hashes:
        print('[ERROR] Не указано ни одного валидного SHA-256 хеша. Используйте --hash-file, --hash и/или --file-to-hash.')
        sys.exit(1)
    return hashes


def compile_expression(hash_list):
    expression = []
    for hash in hash_list:
        expression.append({'type':'params','value':{'ex_type': 3, 'str2': hash, 'str_op':0}})
    return expression


def get_hash_list(get_category_api_response):
    hash_list = []
    for inclusion in get_category_api_response['pCategory']['inclusions']:
        if 'str2' in inclusion['value']:
            hash_list.append(inclusion['value']['str2'])
    return hash_list


def main():
    parser = argparse.ArgumentParser(description='Скрипт, наполняющий категорию приложений в KSC из SHA-256 хешей или файлов')
    parser.add_argument('--address', required=False, default='127.0.0.1', help='Адрес KSC сервера (Если опция не указана: по умолчанию - 127.0.0.1)')
    parser.add_argument('--port', required=False, default='13299', help='Порт API на KSC (Если опция не указана: по умолчанию - 13299)')
    parser.add_argument('--username', required=True, help='Логин для аутентификации на KSC (пароль будет запрошен интерактивно безопасным способом)')
    parser.add_argument('--internal', required=False, action='store_true', help='Производить аутентификацию на KSC API как внутренний пользователь KSC (с логином и паролем из опций --username, --password)')
    parser.add_argument('--hash-file', help='Файл с хешами SHA-256 (каждый хеш на отдельной строке)')
    parser.add_argument('--hash', help='Одиночный SHA-256 хеш для добавления в категорию')
    parser.add_argument('--file-to-hash', action='append', metavar='FILE', help='Файл, SHA-256 хеш которого будет вычислен и добавлен в категорию (опцию можно указать несколько раз)')
    parser.add_argument('--category', required=True, help='Имя категории приложений на KSC сервере для наполнения')

    args = parser.parse_args()

    if not args.hash_file and not args.hash and not args.file_to_hash:
        parser.error('Укажите --hash-file, --hash или --file-to-hash')

    hashes = load_hashes(args.hash_file, args.hash, args.file_to_hash)

    password = getpass(prompt=f'Введите пароль от учетной записи "{args.username}": ')
    b64_user = base64.b64encode(args.username.encode()).decode()
    b64_pass = base64.b64encode(password.encode()).decode()
    is_internal = str(int(args.internal))

    session = requests.Session()
    session.verify = False
    disable_warnings(exceptions.InsecureRequestWarning)

    API_URL = f"https://{args.address}:{args.port}/api/v1.0/"
    headers = {
        'Authorization':f'KSCBasic user="{b64_user}", pass="{b64_pass}", internal="{is_internal}"'
    }

    try:
        ksc_api_auth = session.post(f'{API_URL}Session.StartSession', headers=headers, json={})
        if ksc_api_auth.status_code == 401:
            ksc_auth_header = ksc_api_auth.headers.get('X-KSC-Session')
            mfa_code = input(f"[WARNING] На аккаунте \"{args.username}\" включена дфухфакторная аутентификация! Введите код для аутентификации: ")
            session.headers.update({ 'X-KSC-Session': ksc_auth_header })
            mfa_headers = {'Authorization': f'KSCMFA totp="{mfa_code}"'}
            session.post(f'{API_URL}Session.StartSession', headers=mfa_headers, json={})
        else:
            ksc_auth_header = ksc_api_auth.json()['PxgRetVal']
            session.headers.update({ 'X-KSC-Session': ksc_auth_header })
    except Exception:
        print("[ERROR] Произошла ошибка при аутентификации! Проверьте логин, пароль (а также код mfa при его наличии) на корректность, а также наличие необходимых прав у учетной записи на добавлени категории")
        sys.exit(1)

    try:
        category = {
            'name':args.category,
            'CategoryType': 0,
            'inclusions':compile_expression(hashes)
        }

        create_category = session.post(f'{API_URL}FileCategorizer2.CreateCategory', json={ 'pCategory': category }).json()

        if 'PxgError' in create_category:
            if create_category['PxgError']['code'] == 1224:
                category_id = 0
                while True:
                    get_category = session.post(f'{API_URL}FileCategorizer2.GetCategory', json={'nCategoryId':category_id}).json()
                    if ('PxgError' not in get_category) and (get_category['pCategory']['name'] == category['name']):
                        combined_hashes = list(set(hashes + get_hash_list(get_category)))
                        category = {
                            'name':args.category,
                            'CategoryType': 0,
                            'inclusions':compile_expression(combined_hashes)
                        }
                        session.post(f'{API_URL}FileCategorizer2.UpdateCategory', json={ 'nCategoryId': category_id, 'pCategory': category })
                        break
                    category_id += 1
        print("[SUCCESS] Категория с хешами была успешно импортирована!")

    except Exception as error:
        print("[ERROR] Произошла ошибка!")
        print(error)
        sys.exit(1)
    finally:
        session.post(f'{API_URL}Session.EndSession')


if __name__ == '__main__':
    main()