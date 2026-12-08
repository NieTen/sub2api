#!/usr/bin/env bash
# 从当前仓库源码构建 Sub2API，并使用本地目录版 Docker Compose 启动全部服务。

set -Eeuo pipefail
umask 077

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/docker-compose.local.yml"
ENV_EXAMPLE_FILE="${SCRIPT_DIR}/.env.example"
ENV_FILE="${SCRIPT_DIR}/.env"
POSTGRES_DATA_DIR="${SCRIPT_DIR}/postgres_data"

readonly SCRIPT_DIR REPO_ROOT COMPOSE_FILE ENV_EXAMPLE_FILE ENV_FILE POSTGRES_DATA_DIR

COLOR_RED='\033[0;31m'
COLOR_GREEN='\033[0;32m'
COLOR_YELLOW='\033[1;33m'
COLOR_BLUE='\033[0;34m'
COLOR_RESET='\033[0m'

print_info() {
    printf '%b[信息]%b %s\n' "${COLOR_BLUE}" "${COLOR_RESET}" "$1"
}

print_success() {
    printf '%b[成功]%b %s\n' "${COLOR_GREEN}" "${COLOR_RESET}" "$1"
}

print_warning() {
    printf '%b[警告]%b %s\n' "${COLOR_YELLOW}" "${COLOR_RESET}" "$1"
}

die() {
    printf '%b[错误]%b %s\n' "${COLOR_RED}" "${COLOR_RESET}" "$1" >&2
    exit 1
}

command_exists() {
    command -v "$1" >/dev/null 2>&1
}

require_file() {
    [[ -f "$1" ]] || die "缺少必要文件：$1"
}

read_env_value() {
    local wanted_key="$1"

    awk -v wanted_key="${wanted_key}" '
        BEGIN {
            found = 0
        }
        {
            line = $0
            sub(/\r$/, "", line)
            separator = index(line, "=")
            key = separator == 0 ? "" : substr(line, 1, separator - 1)
            if (key == wanted_key) {
                value = substr(line, separator + 1)
                found = 1
            }
        }
        END {
            if (found) {
                print value
            }
        }
    ' "${ENV_FILE}"
}

replace_env_value() {
    local wanted_key="$1"
    local replacement="$2"
    local temporary_file

    temporary_file="$(mktemp "${ENV_FILE}.tmp.XXXXXX")"

    if ! awk -v wanted_key="${wanted_key}" -v replacement="${replacement}" '
        BEGIN {
            replaced = 0
        }
        {
            line = $0
            sub(/\r$/, "", line)
            separator = index(line, "=")
            key = separator == 0 ? "" : substr(line, 1, separator - 1)
            if (key == wanted_key) {
                if (!replaced) {
                    print wanted_key "=" replacement
                }
                replaced = 1
                next
            }
            print line
        }
        END {
            if (!replaced) {
                print wanted_key "=" replacement
            }
        }
    ' "${ENV_FILE}" >"${temporary_file}"; then
        rm -f "${temporary_file}"
        die "更新 ${ENV_FILE} 失败。"
    fi

    chmod 600 "${temporary_file}"
    mv "${temporary_file}" "${ENV_FILE}"
}

generate_secret() {
    openssl rand -hex 32
}

prepare_env_file() {
    local postgres_password
    local jwt_secret
    local totp_encryption_key
    local needs_secret_generation=false
    local database_initialized=false

    if [[ ! -f "${ENV_FILE}" ]]; then
        cp "${ENV_EXAMPLE_FILE}" "${ENV_FILE}"
        print_info "已根据 .env.example 创建 .env。"
    fi
    chmod 600 "${ENV_FILE}"

    postgres_password="$(read_env_value POSTGRES_PASSWORD)"
    jwt_secret="$(read_env_value JWT_SECRET)"
    totp_encryption_key="$(read_env_value TOTP_ENCRYPTION_KEY)"

    if [[ -f "${POSTGRES_DATA_DIR}/PG_VERSION" ]]; then
        database_initialized=true
    fi

    if [[ -z "${postgres_password}" || "${postgres_password}" == "change_this_secure_password" ]]; then
        if [[ "${database_initialized}" == true ]]; then
            die "PostgreSQL 已初始化，不能自动修改数据库密码。请先在 ${ENV_FILE} 中填写现有的 POSTGRES_PASSWORD。"
        fi
        needs_secret_generation=true
    fi
    if [[ -z "${totp_encryption_key}" && "${database_initialized}" == true ]]; then
        die "PostgreSQL 已初始化，但 TOTP_ENCRYPTION_KEY 为空。请恢复原密钥，自动生成新密钥会导致已有两步验证数据无法解密。"
    fi
    if [[ -z "${jwt_secret}" && "${database_initialized}" == true ]]; then
        print_warning "JWT_SECRET 为空，将生成固定密钥；现有登录会话将失效。"
    fi
    if [[ -z "${jwt_secret}" || -z "${totp_encryption_key}" ]]; then
        needs_secret_generation=true
    fi

    if [[ "${needs_secret_generation}" == true ]]; then
        command_exists openssl || die "缺少 openssl，请安装后重试。"
    fi

    if [[ -z "${postgres_password}" || "${postgres_password}" == "change_this_secure_password" ]]; then
        if ! postgres_password="$(generate_secret)"; then
            die "生成 POSTGRES_PASSWORD 失败。"
        fi
        [[ -n "${postgres_password}" ]] || die "生成 POSTGRES_PASSWORD 失败。"
        replace_env_value POSTGRES_PASSWORD "${postgres_password}"
        print_info "已生成并保存 POSTGRES_PASSWORD。"
    fi

    if [[ -z "${jwt_secret}" ]]; then
        if ! jwt_secret="$(generate_secret)"; then
            die "生成 JWT_SECRET 失败。"
        fi
        [[ -n "${jwt_secret}" ]] || die "生成 JWT_SECRET 失败。"
        replace_env_value JWT_SECRET "${jwt_secret}"
        print_info "已生成并保存 JWT_SECRET。"
    fi

    if [[ -z "${totp_encryption_key}" ]]; then
        if ! totp_encryption_key="$(generate_secret)"; then
            die "生成 TOTP_ENCRYPTION_KEY 失败。"
        fi
        [[ -n "${totp_encryption_key}" ]] || die "生成 TOTP_ENCRYPTION_KEY 失败。"
        replace_env_value TOTP_ENCRYPTION_KEY "${totp_encryption_key}"
        print_info "已生成并保存 TOTP_ENCRYPTION_KEY。"
    fi
}

run_source_compose() {
    # 第二份配置从标准输入读取，只覆盖应用镜像来源，其余生产配置保持不变。
    docker compose \
        --project-directory "${SCRIPT_DIR}" \
        --env-file "${ENV_FILE}" \
        -f "${COMPOSE_FILE}" \
        -f - \
        "$@" <<'YAML'
services:
  sub2api:
    image: sub2api:local
    pull_policy: build
    build:
      context: ..
      dockerfile: Dockerfile
      args:
        NPM_CONFIG_REGISTRY: ${NPM_CONFIG_REGISTRY:-https://registry.npmmirror.com}
        GOPROXY: ${GOPROXY:-https://goproxy.cn,direct}
        GOSUMDB: ${GOSUMDB:-sum.golang.google.cn}
YAML
}

main() {
    local server_port
    local wait_supported=false

    printf '\n==========================================\n'
    printf '  Sub2API 本地源码一键构建并启动\n'
    printf '==========================================\n\n'

    command_exists docker || die "未安装 Docker。"
    docker compose version >/dev/null 2>&1 || die "未安装 Docker Compose v2。"
    docker info >/dev/null 2>&1 || die "无法连接 Docker 服务，请确认 Docker 已启动且当前用户有权限。"

    require_file "${COMPOSE_FILE}"
    require_file "${ENV_EXAMPLE_FILE}"
    require_file "${REPO_ROOT}/Dockerfile"

    mkdir -p \
        "${SCRIPT_DIR}/data" \
        "${POSTGRES_DATA_DIR}" \
        "${SCRIPT_DIR}/redis_data"
    prepare_env_file

    print_info "正在校验 Docker Compose 配置……"
    run_source_compose config >/dev/null
    if run_source_compose config --images | grep -Fqx 'ghcr.io/nieten/sub2api:latest'; then
        die "合并后的 Compose 配置仍包含不可用的 GHCR 镜像，已停止执行。"
    fi

    print_info "正在从当前源码构建镜像并启动服务，首次构建可能需要几分钟……"
    if docker compose up --help 2>/dev/null | grep -q -- '--wait'; then
        wait_supported=true
        run_source_compose up -d --build --wait --wait-timeout 300
    else
        run_source_compose up -d --build
    fi

    if [[ "${wait_supported}" == true ]]; then
        print_success "Sub2API 已完成构建，所有服务均已启动并通过健康检查。"
    else
        print_success "Sub2API 已完成构建，容器启动命令已执行。"
        print_warning "当前 Docker Compose 不支持 --wait，请通过下方状态和日志确认服务健康。"
    fi
    printf '\n'
    docker compose \
        --project-directory "${SCRIPT_DIR}" \
        --env-file "${ENV_FILE}" \
        -f "${COMPOSE_FILE}" \
        ps
    printf '\n'
    server_port="$(read_env_value SERVER_PORT)"
    server_port="${server_port:-8080}"
    print_info "访问地址：http://服务器IP:${server_port}"
    print_info "查看日志：cd ${SCRIPT_DIR} && docker compose -f docker-compose.local.yml logs -f sub2api"
    print_warning "密钥保存在 ${ENV_FILE}，请勿泄露或提交到 Git。"
}

main "$@"
