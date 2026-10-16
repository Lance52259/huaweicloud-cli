# ListApps

按照名称分页查询应用。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/app-center/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    应用名称。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

```bash
hcloud Workspace ListApps --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    唯一标识。
  items.[N].tenant_id
    string    租户id。
  items.[N].name
    string    应用名称。
  items.[N].version
    string    版本号。
  items.[N].description
    string    描述。
  items.[N].authorization_type
    string    * `ALL_USER` - 全部用户
    * `ASSIGN_USER` - 授权指定用户
  items.[N].app_file_store.store_type
    string    存储方式：
    * `OBS` -  OBS桶存储。
    * `LINK` - 外部存储,使用的可访问下载链接。
  items.[N].app_file_store.bucket_store.bucket_name
    string    桶名称固定格式:wks-appcenter-{project_id};
    需先调用桶授权接口进行授权。
  items.[N].app_file_store.bucket_store.bucket_file_path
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
  items.[N].app_file_store.file_link
    string    文件下载完整路径。
  items.[N].app_icon_url
    string    应用图标路径。
  items.[N].install_type
    string    安装方式：
      * `QUIET_INSTALL` - 静默安装。
        安装命令(静默安装命令)，例: ${FILE_PATH} /S。
      * `UNZIP_INSTALL` - 解压安装。
        例: unzip ${FILE_PATH}。
      * `GUI_INSTALL` - 用户通过GUI界面安装。
    install_type为QUIET_INSTALL、UNZIP_INSTALL时install_command非空。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  items.[N].install_command
    string    安装命令(静默安装命令)。
    例: ${FILE_PATH} /S。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  items.[N].uninstall_command
    string    卸载命令(静默卸载命令)。
    例: msiexec /uninstall ${FILE_PATH} /quiet。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  items.[N].support_os
    string    系统类型：
    * `Linux` -
    * `Windows` -
    * `Other` -
  items.[N].status
    string    应用状态(正常、禁用)
    * 'NORMAL' - 正常
    * 'FORBIDDEN' - 禁用状态
  items.[N].application_source
    string    应用来源：
    * `CUSTOM` - 用户上传
    * `SYSTEM` - 内置应用
    * `MARKET` - 市场应用
  items.[N].create_time
    string    应用创建时间。
  items.[N].catalog_id
    string    分类ID。
  items.[N].catalog
    string    分类名称。
  items.[N].install_info
    string    安装信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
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
      "create_time": "2024-12-25T06:56:33.477Z",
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
