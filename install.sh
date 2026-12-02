#!/usr/bin/env bash

# Install script template for Linux and macOS
# Downloads the latest release from GitHub Releases, verifies SHA256 integrity,
# extracts the package, and links the binary to /usr/local/bin/ for global access.
#
# Usage:
#   ./install.sh          # Interactive mode (prompts for confirmation)
#   ./install.sh -y       # Non-interactive mode (skip all prompts)
#
# Placeholder replacements (performed by CI via sed):
#   {GITHUB_REPO}    - GitHub repository (e.g., owner/repo)
#   {PACKAGE_NAME}   - Release package name prefix
#   {CLI_TOOL_NAME}  - CLI binary name
#   {SHORT_CLI_NAME} - Short product name for prompts

set -e

# Interactive mode flag: set to 0 to skip all prompts (non-interactive mode)
global_flag=1

# Global variables for download and installation
download_url=''
sha256_url=''
cli_path=''
archive_file=''
version=''

# Parse CLI arguments: -y flag enables non-interactive mode
if [[ $# -ge 1 && $1 == "-y" ]]; then
    global_flag=0
else
    global_flag=1
fi

# Prompt user for Y/n confirmation; skips if global_flag is 0 (non-interactive)
# Args: $1=prompt message, $2=global_flag, $3=cancellation message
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

# Prompt user to confirm or customize download path
# Args: $1=prompt message, $2=global_flag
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
        cli_path=${flag}
    elif [[ "${flag}" == "y" ]] || [[ "${flag}" == "Y" ]] || [[ "${flag}" == "" ]]; then
        return 0
    else
        echo -e "\033[31mInstallation failed. Cause: Invalid characters. \033[0m"
        exit 1
    fi
}

# Fetch the latest release version from GitHub releases page
function get_latest_version() {
    version=$(curl -sL -o /dev/null -w '%{url_effective}' "https://github.com/{GITHUB_REPO}/releases/latest" | awk -F '/' '{print $NF}')
    if [ -z "${version}" ]; then
        echo -e "\033[31mInstallation failed. Cause: Failed to get latest version. \033[0m"
        exit 1
    fi
}

# Detect OS and architecture, set archive filename and download URLs
function check_system() {
    if [ "$(uname)" == "Darwin" ]; then
        if [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            archive_file="{PACKAGE_NAME}-darwin-amd64.tar.gz"
        else
            archive_file="{PACKAGE_NAME}-darwin-arm64.tar.gz"
        fi
    elif [ "$(uname)" == "Linux" ]; then
        if [ $(echo $HOSTTYPE) == 'aarch64' ]; then
            archive_file="{PACKAGE_NAME}-linux-arm64.tar.gz"
        elif [ $(echo $HOSTTYPE) == 'x86_64' ]; then
            archive_file="{PACKAGE_NAME}-linux-amd64.tar.gz"
        fi
    elif [ "$(expr substr $(uname -s) 1 10)" == "MINGW64_NT" ]; then
        echo -e "\033[31mInstallation failed. Cause: The script is not supported in the current environment. \033[0m"
        exit 1
    else
        echo -e "\033[31mInstallation failed. Cause: {SHORT_CLI_NAME} is not supported in this environment. \033[0m"
        exit 1
    fi

    if [ -z "${archive_file}" ]; then
        echo -e "\033[31mInstallation failed. Cause: Unsupported architecture. \033[0m"
        exit 1
    fi

    download_url="https://github.com/{GITHUB_REPO}/releases/download/${version}/${archive_file}"
    sha256_url="${download_url}.sha256"
}

# Download SHA256 checksum file and verify package integrity
function check_integrity() {
    curl -L "${sha256_url}" -o "${cli_path}${archive_file}.sha256" || { echo -e "\033[31mFailed to download SHA256 checksum file.\033[0m"; exit 1; }
    calculated_hash="$(sha256sum "${cli_path}${archive_file}" | awk '{print $1}')"
    download_hash="$(awk '{print $1}' "${cli_path}${archive_file}.sha256")"
    if [ "${calculated_hash}" != "${download_hash}" ]; then
        rm -rf "${cli_path}${archive_file}"
        rm -rf "${cli_path}${archive_file}.sha256"
        echo -e "\033[31mInstallation failed. Cause: Failed to verify integrity for the downloaded package. \033[0m"
        exit 1
    fi
    rm -rf "${cli_path}${archive_file}.sha256"
}

# Main installation flow: version detection, download, integrity check, extract, and link
setup() {
    get_latest_version
    check_system
    cli_path="/usr/local/{CLI_TOOL_NAME}/"
    assert_download_path "Download {SHORT_CLI_NAME} to the default '/usr/local/{CLI_TOOL_NAME}/' directory? To change directory, enter 'n'." ${global_flag}

    # Create target directory if it does not exist
    if [ ! -d ${cli_path} ]; then
        mkdir -p ${cli_path}
    fi

    # Download release package
    curl -L "${download_url}" -o "${cli_path}${archive_file}" || { echo -e "\033[31mFailed to download package.\033[0m"; exit 1; }

    # Verify SHA256 checksum against downloaded package
    check_integrity

    # Extract archive to target directory
    tar -zxvf "${cli_path}${archive_file}" -C ${cli_path} || { echo -e "\033[31mFailed to extract package.\033[0m"; exit 1; }
    rm -rf "${cli_path}${archive_file}"

    # Move binary to /usr/local/bin/ for global access
    cli_link_path="/usr/local/bin/{CLI_TOOL_NAME}"
    if [ -e ${cli_link_path} ] || [ -L ${cli_link_path} ]; then
        assert_flag "Delete existing '/usr/local/bin/{CLI_TOOL_NAME}' and move {SHORT_CLI_NAME} to directory '/usr/local/bin/'?" ${global_flag} "{SHORT_CLI_NAME} installed. Run \`${cli_path}{CLI_TOOL_NAME}\` command in any directory."
        rm -rf ${cli_link_path}
    else
        assert_flag "Move {SHORT_CLI_NAME} to directory '/usr/local/bin/'?" ${global_flag} "{SHORT_CLI_NAME} installed. Run \`${cli_path}{CLI_TOOL_NAME}\` command in any directory."
        if [ ! -d /usr/local/bin/ ]; then
            mkdir -p /usr/local/bin/
        fi
    fi

    mv ${cli_path}{CLI_TOOL_NAME} /usr/local/bin/ || { echo -e "\033[31mFailed to move binary to /usr/local/bin/.\033[0m"; exit 1; }

    echo -e "\033[32m{SHORT_CLI_NAME} installed. \033[0m"
    exit
}

# Ensure the whole file is downloaded before executing
setup
