# CreatePersistentStorage

创建WKS存储，目前仅支持创建 SFS3.0 容量型文件系统。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/persistent-storages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    WKS存储名称,名称需满足如下规则:
    1. 名称允许可见字符或空格，不可为全空格。
    2. 长度1~128个字符。
  --storage_metadata.storage_class
    required    string    body    存储类型：
    * `sfs` - sfs3.0存储。
  --storage_metadata.storage_handle
    required    string    body    SFS文件系统名称。
```

## 请求示例

```bash
hcloud WorkspaceApp CreatePersistentStorage --cli-profile=profileName --project_id=value --name=value --storage_metadata.storage_class=value --storage_metadata.storage_handle=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    WKS存储ID。
  name
    string    名称。
  storage_metadata.storage_handle
    string    SFS文件系统名称。
  storage_metadata.storage_class
    string    存储类型：
    * `sfs` - sfs3.0存储。
  storage_metadata.name
    string    名称。
  storage_metadata.region
    string    所在区域。
  storage_metadata.export_location
    string    访问地址:protocol://[bucket-name].sfs3.[region-name].myhuaweicloud.com:port。
  create_time
    string    创建时间。
  user_claim_count
    integer    个人目录声明数量。
  share_claim_count
    integer    共享目录声明数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-06-08T06:50:39.704Z",
  "id": 560329060530520064,
  "name": "user-file-persistent",
  "share_claim_count": 0,
  "storage_metadata": {
    "export_location": "https://sfs3.cn*****.huaweicloud.com:443",
    "name": "sfs-tmp",
    "region": "cn-north-5",
    "storage_class": "sfs",
    "storage_handle": "sfs-tmp"
  },
  "user_claim_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
