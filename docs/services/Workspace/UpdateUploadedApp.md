# UpdateUploadedApp

修改应用。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PATCH /v1/{{project_id}}/app-center/apps/{{app_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID。
  --app_file_store.bucket_store.bucket_file_path
    optional    string    body    OBS对象路径。
    注: bucket_file_path是对象在obs中的完整路径,不能以/开头。
    例如桶存在如下目录结构的数据。
      Bucket:
        ├─dir1
        | ├─object1.txt
        | └─object2.txt
        └─object3.txt
    Object1的路径: dir1/object1.txt
    Object2的路径: dir1/object2.txt
    Object3的路径: object3.txt
  --app_file_store.bucket_store.bucket_name
    optional    string    body    桶名称固定格式:wks-appcenter-{project_id};
    需先调用桶授权接口进行授权。
  --app_file_store.file_link
    optional    string    body    文件下载完整路径。
  --app_file_store.store_type
    optional    string    body    存储方式：
    * `OBS` -  OBS桶存储。
    * `LINK` - 外部存储,使用的可访问下载链接。
  --app_icon_url
    optional    string    body    图片的路径,支持使用可访问的URL地址或DataURIscheme。
    * `可访问的URL` - https://xxx.x.xx.x/xxx/xx.jpg。
    * `DataURIscheme` -  data;image/png;base64,iVBORw0KGgoAAAANS; 注意使用dataURLStream时，最多支持约xxKB大小的图片，且必须是png格式。
  --authorization_type
    optional    string    body    * `ALL_USER` - 全部用户
    * `ASSIGN_USER` - 授权指定用户
  --catalog_id
    optional    string    body    分类ID。
  --description
    optional    string    body    描述。
  --install_command
    optional    string    body    安装命令(静默安装命令)。
    例: ${FILE_PATH} /S。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  --install_info
    optional    string    body    安装信息。
  --install_type
    optional    string    body    安装方式：
      * `QUIET_INSTALL` - 静默安装。
        安装命令(静默安装命令)，例: ${FILE_PATH} /S。
      * `UNZIP_INSTALL` - 解压安装。
        例: unzip ${FILE_PATH}。
      * `GUI_INSTALL` - 用户通过GUI界面安装。
    install_type为QUIET_INSTALL、UNZIP_INSTALL时install_command非空。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  --name
    optional    string    body    应用名称,名称需满足如下规则:
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度1~128个字符。
  --status
    optional    string    body    应用状态(正常、禁用)
    * 'NORMAL' - 正常
    * 'FORBIDDEN' - 禁用状态
  --support_os
    optional    string    body    系统类型：
    * `Linux` -
    * `Windows` -
    * `Other` -
  --uninstall_command
    optional    string    body    卸载命令(静默卸载命令)。
    例: msiexec /uninstall ${FILE_PATH} /quiet。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  --version
    optional    string    body    版本号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateUploadedApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateUploadedApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_file_store": {
      "bucket_store": {
        "bucket_file_path": "app-file/xxxx.exe",
        "bucket_name": "wks-appcenter-xxxx"
      },
      "file_link": "https://host-addresss/xxxxx.jpg",
      "store_type": "OBS"
    },
    "app_icon_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAUAAAAFCAYAAACNbyblAAAAHElEQVQI12P4//8 /w38GIAXDIBKE0DHxgljNBAAO9TXL0Y4OHwAAAABJRU5ErkJggg==",
    "authorization_type": "ALL_USER",
    "catalog_id": "xxxx-xxx-xxxx",
    "description": "xxx",
    "install_command": "${FILE_PATH} /S",
    "install_info": "xxxx-xxx-xxxx",
    "install_type": "QUIET_INSTALL",
    "name": "notepad++.exe",
    "status": "NORMAL",
    "support_os": "Windows",
    "uninstall_command": "msiexec /uninstall ${FILE_PATH} /quiet",
    "version": "v1.1.1"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateUploadedApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识。
  tenant_id
    string    租户id。
  name
    string    应用名称。
  version
    string    版本号。
  description
    string    描述。
  authorization_type
    string    * `ALL_USER` - 全部用户
    * `ASSIGN_USER` - 授权指定用户
  app_file_store.store_type
    string    存储方式：
    * `OBS` -  OBS桶存储。
    * `LINK` - 外部存储,使用的可访问下载链接。
  app_file_store.bucket_store.bucket_name
    string    桶名称固定格式:wks-appcenter-{project_id};
    需先调用桶授权接口进行授权。
  app_file_store.bucket_store.bucket_file_path
    string    OBS对象路径。
    注: bucket_file_path是对象在obs中的完整路径,不能以/开头。
    例如桶存在如下目录结构的数据。
      Bucket:
        ├─dir1
        | ├─object1.txt
        | └─object2.txt
        └─object3.txt
    Object1的路径: dir1/object1.txt
    Object2的路径: dir1/object2.txt
    Object3的路径: object3.txt
  app_file_store.file_link
    string    文件下载完整路径。
  app_icon_url
    string    应用图标路径。
  install_type
    string    安装方式：
      * `QUIET_INSTALL` - 静默安装。
        安装命令(静默安装命令)，例: ${FILE_PATH} /S。
      * `UNZIP_INSTALL` - 解压安装。
        例: unzip ${FILE_PATH}。
      * `GUI_INSTALL` - 用户通过GUI界面安装。
    install_type为QUIET_INSTALL、UNZIP_INSTALL时install_command非空。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  install_command
    string    安装命令(静默安装命令)。
    例: ${FILE_PATH} /S。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  uninstall_command
    string    卸载命令(静默卸载命令)。
    例: msiexec /uninstall ${FILE_PATH} /quiet。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  support_os
    string    系统类型：
    * `Linux` -
    * `Windows` -
    * `Other` -
  status
    string    应用状态(正常、禁用)
    * 'NORMAL' - 正常
    * 'FORBIDDEN' - 禁用状态
  application_source
    string    应用来源：
    * `CUSTOM` - 用户上传
    * `SYSTEM` - 内置应用
    * `MARKET` - 市场应用
  create_time
    string    应用创建时间。
  catalog_id
    string    分类ID。
  catalog
    string    分类名称。
  install_info
    string    安装信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_file_store": {
    "bucket_store": {
      "bucket_file_path": "app-file/xxxx.exe",
      "bucket_name": "wks-appcenter-xxxx"
    },
    "file_link": "https://host-addresss/xxxxx.jpg",
    "store_type": "OBS"
  },
  "app_icon_url": "https://host-addresss/xxxxx",
  "application_source": "CUSTOM",
  "authorization_type": "ALL_USER",
  "catalog": "其他",
  "catalog_id": 1,
  "create_time": "2024-12-25T06:58:19.765Z",
  "description": "测试应用。",
  "id": "x-xx-xxx",
  "install_command": "${FILE_PATH} /S",
  "install_info": "安装信息",
  "install_type": "QUIET_INSTALL",
  "name": "xxx.exe",
  "status": "NORMAL",
  "support_os": "Windows",
  "tenant_id": "xxx-xx-x-xx",
  "uninstall_command": "msiexec /uninstall ${FILE_PATH} /quiet",
  "version": "v1.1.1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
