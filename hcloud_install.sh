#!/usr/bin/env bash

set -e

# Artificially giving global flag after review-feedback. set 'global_flag=0' to disable interactive mode
global_flag=1

download_url=''
hcloud_path=''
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
        hcloud_path=${flag}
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
            download_url="https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/latest/huaweicloud-cli-mac-amd64-beta.tar.gz"
        else
            download_url="https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/latest/huaweicloud-cli-mac-arm64-beta.tar.gz"
        fi
    elif [ "$(uname)" == "Linux" ]; then
        if [ $(echo $HOSTTYPE) == 'aarch64' ]; then
            download_url="https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/latest/huaweicloud-cli-linux-arm64-beta.tar.gz"
        elif [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            download_url="https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/latest/huaweicloud-cli-linux-amd64-beta.tar.gz"
        fi
    elif [ "$(expr substr $(uname -s) 1 10)" == "MINGW64_NT" ]; then
        echo -e "\033[31mInstallation failed. Cause: This script is not supported in this environment. \033[0m"
        exit 1
    else
        echo -e "\033[31mInstallation failed. Cause: HCloud CLI is not supported in this environment. \033[0m"
        exit 1
    fi
}

function get_version {
    get_current_version=$(/usr/local/bin/hcloud version)
    if [[ ${get_current_version} =~ "当前版本:" ]]; then
        current_version=${get_current_version#*:}
    elif [[ ${get_current_version} =~ "The current version is " ]]; then
        current_version=${get_current_version#*is }
    elif [[ ${get_current_version} =~ [0-9]{1,2}.([0-9]{1,2}.)?[0-9]{1,2}.[0-9]{1,2} ]]; then
        current_version=${get_current_version}
    else
        current_version=''
    fi
}

function final_message {
    if [ -n "${current_version}" ]; then
        echo -e "\033[32mHCloud CLI installed. Current version: ${current_version} \033[0m"
    else
        echo -e "\033[32mHCloud CLI installed. \033[0m"
    fi
}

setup() {
    check_system
    hcloud_path="/usr/local/hcloud/"
    assert_download_path "Download HCloud CLI to the default '/usr/local/hcloud/' directory? To change directory, enter 'n'." ${global_flag}
    if [ ! -d ${hcloud_path} ]; then
        mkdir -p ${hcloud_path}
    fi
    curl --insecure -L ${download_url} -o ${hcloud_path}huaweicloud-cli.tar.gz
    tar -zxvf ${hcloud_path}huaweicloud-cli.tar.gz -C ${hcloud_path}
    rm -rf ${hcloud_path}huaweicloud-cli.tar.gz


    hcloud_link_path="/usr/local/bin/hcloud"
    if [ -e ${hcloud_link_path} ] || [ -L ${hcloud_link_path} ]; then
        assert_flag "Delete existing '/usr/local/bin/hcloud' and create a symbolic link for HCloud CLI in '/usr/local/bin/'?" ${global_flag} "HCloud CLI installed. Run \`export PATH=\$PATH:${hcloud_path}\` to add HCloud CLI as a PATH environment variable."
        rm -rf ${hcloud_link_path}
    else
        assert_flag "Create symbolic link for HCloud CLI in '/usr/local/bin/'?" ${global_flag} "HCloud CLI installed. Run \`export PATH=\$PATH:${hcloud_path}\` to add HCloud CLI as a PATH environment variable."
        if [ ! -d /usr/local/bin/ ]; then
            mkdir -p /usr/local/bin/
        fi
    fi
    ln -s ${hcloud_path}hcloud /usr/local/bin/


    assert_flag "Turn on autocomplete for HCloud CLI?" ${global_flag} "HCloud CLI installed. Run \`hcloud auto-complete on\` to turn on autocomplete."
    complete_flag=$(/usr/local/bin/hcloud auto-complete on)
    get_version
    if [[ ${complete_flag} =~ "配置成功!自动补全仅支持bash,若配置未生效请执行\`bash\`命令" ]] || [[ ${complete_flag} =~ "Autocomplete enabled. Only bash is supported for autocomplete. If the configuration does not take effect, run the \`bash\` command." ]]; then
        final_message
        bash
        exit
    elif [[ ${complete_flag} =~ "[USE_ERROR]已配置自动补全,不能重复配置" ]] || [[ ${complete_flag} =~ "[USE_ERROR]Autocomplete has been enabled and cannot be enabled again." ]]; then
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