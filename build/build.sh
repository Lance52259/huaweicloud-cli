VERSION=1.0.0
FULLVERSION="$VERSION"

PROJECT="hwcloudcli"
LOCAL_PATH="$(readlink -e "$(dirname "$0")")"
PRJ_PATH="$(readlink -e "${LOCAL_PATH}/..")"
BIN_PATH="${PRJ_PATH}/bin/"
SRC_PATH="${PRJ_PATH}"

GOOS_LINUX="linux"
GOOS_WIN="windows"
GOOS_MAC="mac"

GOARCH_X86="386"
GOARCH_X64="amd64"
GOARCH_ARM="arm64"

buildHelp="build format: sh build.sh <GOOS> {linux | windows | mac}  <GOARCH> {386 | amd64 | arm64}"

function genMeta() {

    cd $PRJ_PATH
    echo "generating meta ..."
    go-bindata -o resource/resource.go -pkg resource metaFile/...
    echo "generate meta successful"
    cd -
}


function buildLinux() {

    arch=$1
    if [[ $GOARCH_X86 != $arch && $GOARCH_X64 != $arch && $GOARCH_ARM != $arch ]]; then
        echo "linux support arch: 386, amd64, arm64"
        echo $buildHelp
        exit
    fi

    genMeta

    cd $SRC_PATH
    echo "building project ..."
    CGO_ENABLED=0 GOOS=linux GOARCH=${arch} go build  -ldflags "-X $PROJECT/config.version=$FULLVERSION" -o bin/hcloud
    tar zcvf bin/huaweicloud-cli-linux-${VERSION}-${arch}.tgz -C bin hcloud
    echo "build project successful"
    cd -
}


function buildWindows() {

    arch=$1
    if [[ $GOARCH_X86 != $arch && $GOARCH_X64 != $arch ]]; then
        echo "windows support arch: 386, amd64"
        echo $buildHelp
        exit
    fi

    genMeta

    cd $SRC_PATH
    echo "building project ..."
    CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build  -ldflags "-X $PROJECT/config.version=$FULLVERSION" -o hcloud.exe
    zip huaweicloud-cli-windows-${VERSION}-${arch}.zip hcloud.exe
    cp huaweicloud-cli-windows-${VERSION}-${arch}.zip bin
    rm hcloud.exe
    rm huaweicloud-cli-windows-${VERSION}-${arch}.zip
    echo "build project successful"
    cd -
}


function buildMac() {

    arch=$1
    if [[ $GOARCH_X86 != $arch && $GOARCH_X64 != $arch ]]; then
        echo "mac support arch: 386, amd64"
        echo $buildHelp
        exit
    fi

    genMeta

    cd $SRC_PATH
    echo "building project ..."
    CGO_ENABLED=0 GOOS=darwin GOARCH=$arch go build  -ldflags "-X $PROJECT/config.version=$FULLVERSION" -o bin/hcloud
    tar zcvf bin/huaweicloud-cli-mac-${VERSION}-${arch}.tgz -C bin hcloud
    echo "build project successful"
    cd -
}

function build() {

    if [ $# -lt 2 ]; then
        echo $buildHelp
        exit
    fi

    if [ $GOOS_LINUX = $1 ]; then
        buildLinux $2
    elif [ $GOOS_WIN = $1 ]; then
        buildWindows $2
    elif [ $GOOS_MAC = $1 ]; then
        buildMac $2
    else
        echo $buildHelp
        exit
    fi
}

build $1 $2
