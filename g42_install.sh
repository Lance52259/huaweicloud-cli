#!/usr/bin/env bash

set -e

# Artificially giving global flag after review-feedback. set 'global_flag=0' to disable interactive mode
global_flag=1

download_url=''
g42_path=''
current_version=''

if [[ $# -ge 1 && $1 == "-y" ]]; then
    global_flag=0
else
    global_flag=1
fi

function assert_flag {
    if [[ $2 -eq 0 ]]; then
        return 0
    fi

    echo -n "$1 [Y/n] "
    read flag
    if [[ ! "${flag}" == "y" && ! "${flag}" == "Y" && ! "${flag}" == "" ]]; then
        echo "'${flag}'"
        echo -e "\033[32m$3 \033[0m"
        exit 1
    fi
}

function assert_download_path {
    if [[ $2 -eq 0 ]]; then
        return 0
    fi

    echo -n "$1 [Y/n] "
    read flag
    if [[ "${flag}" == "n" ]] || [[ "${flag}" == "N" ]]; then
        echo "'${flag}'"
        read -ep "Specify an absolute path in '/xx/xx/xx/' format: " flag
        if [[ ! ${flag} = /* ]] || [[ ! ${flag} = */ ]] ; then
            read -ep "Invalid directory. Specify an absolute path in '/xx/xx/xx/' format: " flag
            if [[ ! ${flag} = /* ]] || [[ ! ${flag} = */ ]] ; then
                echo -e "\033[31mInstallation failed. Cause: Invalid directory. \033[0m"
                exit 1
            fi
        fi
        g42_path=${flag}
    elif [[ "${flag}" == "y" ]] || [[ "${flag}" == "Y" ]] || [[ "${flag}" == "" ]]; then
        return 0
    else
        echo "'${flag}'"
        echo -e "\033[31mInstallation failed. Cause: Invalid characters. \033[0m"
        exit 1
    fi
}

function check_system {
    if [ "$(uname)" == "Darwin" ]; then
        if [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            download_url="DEPOSITORYlatest/g42cloud-cli-mac-amd64.tar.gz"
        else
            download_url="DEPOSITORYlatest/g42cloud-cli-mac-arm64.tar.gz"
        fi
    elif [ "$(uname)" == "Linux" ]; then
        if [ $(echo $HOSTTYPE) == 'aarch64' ]; then
            download_url="DEPOSITORYlatest/g42cloud-cli-linux-arm64.tar.gz"
        elif [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            download_url="DEPOSITORYlatest/g42cloud-cli-linux-amd64.tar.gz"
        fi
    elif [ "$(expr substr $(uname -s) 1 10)" == "MINGW64_NT" ]; then
        echo -e "\033[31mInstallation failed. Cause: The script is not supported in the current environment. \033[0m"
        exit 1
    else
        echo -e "\033[31mInstallation failed. Cause: G42Cloud CLI is not supported in this environment. \033[0m"
        exit 1
    fi
}

function get_version {
    get_current_version=$(/usr/local/bin/g42 version)
    if [[ ${get_current_version} =~ "当前G42Cloud CLI版本:" ]]; then
        current_version=${get_current_version#*:}
    elif [[ ${get_current_version} =~ "Current G42Cloud CLI version: " ]]; then
        current_version=${get_current_version#*: }
    elif [[ ${get_current_version} =~ [0-9]{1,2}.([0-9]{1,2}.)?[0-9]{1,2}.[0-9]{1,2} ]]; then
        current_version=${get_current_version}
    else
        current_version=''
    fi
}

function final_message {
    if [ -n "${current_version}" ]; then
        echo -e "\033[32mG42Cloud CLI installed. Current version: ${current_version} \033[0m"
    else
        echo -e "\033[32mG42Cloud CLI installed. \033[0m"
    fi
}

setup() {
    check_system
    g42_path="/usr/local/g42/"
    assert_download_path "Download G42Cloud CLI to the default '/usr/local/g42/' directory? To change directory, enter 'n'." ${global_flag}
    if [ ! -d ${g42_path} ]; then
        mkdir -p ${g42_path}
    fi
    curl -L ${download_url} -o ${g42_path}g42cloud-cli.tar.gz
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


    assert_flag "Turn on autocomplete for G42Cloud CLI?" ${global_flag} "G42Cloud CLI installed. Run \`g42 auto-complete on\` to turn on autocomplete."
    complete_flag=$(/usr/local/bin/g42 auto-complete on)
    get_version
    if [[ ${complete_flag} =~ "开启成功!自动补全仅支持bash,若未生效请执行\`bash\`命令" ]] || [[ ${complete_flag} =~ "Autocomplete (bash only) turned on. If it does not work, run the \`bash\` command." ]]; then
        final_message
        bash
        exit
    elif [[ ${complete_flag} =~ "[USE_ERROR]已开启自动补全" ]] || [[ ${complete_flag} =~ "[USE_ERROR]Autocomplete is already on." ]]; then
        echo ${complete_flag}
        final_message
        exit
    else
        echo ${complete_flag}
        final_message
        exit 1
    fi

}

# ensure the whole file is downloaded before executing
setup