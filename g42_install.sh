#!/usr/bin/env bash

set -e

# Artificially giving global flag after review-feedback. set 'global_flag=0' to disable interactive mode
global_flag=1

download_url=''
g42_path=''

if [[ $# -ge 1 && $1 == "-y" ]]; then
    global_flag=0
else
    global_flag=1
fi

function assert_flag() {
    if [[ $2 -eq 0 ]]; then
        return 0
    fi

    echo -n "$1 [Y/n] "
    read flag
    if [[ ! "${flag}" == "y" && ! "${flag}" == "Y" && ! "${flag}" == "" ]]; then
        echo -e "\033[32m$3 \033[0m"
        exit 1
    fi
}

function assert_download_path() {
    if [[ $2 -eq 0 ]]; then
        return 0
    fi

    echo -n "$1 [Y/n] "
    read flag
    if [[ "${flag}" == "n" ]] || [[ "${flag}" == "N" ]]; then
        read -ep "Specify an absolute path in '/xx/xx/xx/' format: " flag
        if [[ ! ${flag} == /* ]] || [[ ! ${flag} == */ ]]; then
            read -ep "Invalid directory. Specify an absolute path in '/xx/xx/xx/' format: " flag
            if [[ ! ${flag} == /* ]] || [[ ! ${flag} == */ ]]; then
                echo -e "\033[31mInstallation failed. Cause: Invalid directory. \033[0m"
                exit 1
            fi
        fi
        g42_path=${flag}
    elif [[ "${flag}" == "y" ]] || [[ "${flag}" == "Y" ]] || [[ "${flag}" == "" ]]; then
        return 0
    else
        echo -e "\033[31mInstallation failed. Cause: Invalid characters. \033[0m"
        exit 1
    fi
}

function check_system() {
    if [ "$(uname)" == "Darwin" ]; then
        if [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            download_url="DEPOSITORY/cli/latest/g42cloud-cli-mac-amd64.tar.gz"
        else
            download_url="DEPOSITORY/cli/latest/g42cloud-cli-mac-arm64.tar.gz"
        fi
    elif [ "$(uname)" == "Linux" ]; then
        if [ $(echo $HOSTTYPE) == 'aarch64' ]; then
            download_url="DEPOSITORY/cli/latest/g42cloud-cli-linux-arm64.tar.gz"
        elif [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            download_url="DEPOSITORY/cli/latest/g42cloud-cli-linux-amd64.tar.gz"
        fi
    elif [ "$(expr substr $(uname -s) 1 10)" == "MINGW64_NT" ]; then
        echo -e "\033[31mInstallation failed. Cause: The script is not supported in the current environment. \033[0m"
        exit 1
    else
        echo -e "\033[31mInstallation failed. Cause: G42Cloud CLI is not supported in this environment. \033[0m"
        exit 1
    fi
}

function check_integrity() {
    curl -L ${download_url}.sha256 -o ${g42_path}g42cloud-cli.tar.gz.sha256
    calculated_hash="$(sha256sum ${g42_path}g42cloud-cli.tar.gz)"
    download_hash="$(cat ${g42_path}g42cloud-cli.tar.gz.sha256)"
    if [ "$(echo ${calculated_hash% *})" != "$(echo ${download_hash% *})" ]; then
        rm -rf ${g42_path}g42cloud-cli.tar.gz
        echo -e "\033[31mInstallation failed. Cause: Failed to verify integrity for the downloaded package. \033[0m"
        exit 1
    fi
    rm -rf ${g42_path}g42cloud-cli.tar.gz.sha256
}

setup() {
    check_system
    g42_path="/usr/local/g42/"
    assert_download_path "Download G42Cloud CLI to the default '/usr/local/g42/' directory? To change directory, enter 'n'." ${global_flag}
    if [ ! -d ${g42_path} ]; then
        mkdir -p ${g42_path}
    fi
    curl -L ${download_url} -o ${g42_path}g42cloud-cli.tar.gz
    check_integrity
    tar -zxvf ${g42_path}g42cloud-cli.tar.gz -C ${g42_path}
    rm -rf ${g42_path}g42cloud-cli.tar.gz

    g42_link_path="/usr/local/bin/g42"
    if [ -e ${g42_link_path} ] || [ -L ${g42_link_path} ]; then
        assert_flag "Delete existing '/usr/local/bin/g42' and create a symbolic link for G42Cloud CLI in '/usr/local/bin/'?" ${global_flag} "G42Cloud CLI installed. Run \`export PATH=\$PATH:${g42_path}\` to add G42Cloud CLI as a PATH environment variable."
        rm -rf ${g42_link_path}
    else
        assert_flag "Create symbolic link for G42Cloud CLI in '/usr/local/bin/'?" ${global_flag} "G42Cloud CLI installed. Run \`export PATH=\$PATH:${g42_path}\` to add G42Cloud CLI as a PATH environment variable."
        if [ ! -d /usr/local/bin/ ]; then
            mkdir -p /usr/local/bin/
        fi
    fi
    ln -s ${g42_path}g42 /usr/local/bin/
    echo -e "\033[32mG42Cloud CLI installed. \033[0m"
    exit
}

# ensure the whole file is downloaded before executing
setup
