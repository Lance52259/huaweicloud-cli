# CinderAcceptVolumeTransferV3

通过云硬盘过户记录ID以及身份认证密钥来接受云硬盘过户。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/os-volume-transfer/{{transfer_id}}/accept`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --transfer_id
    required    string    path    云硬盘ID。
  --accept.auth_key
    required    string    body    云硬盘过户的身份认证密钥。
    
    创建云硬盘过户时会返回该身份认证密钥。
```

## 请求示例

```bash
hcloud EVS CinderAcceptVolumeTransferV3 --cli-profile=profileName --project_id=value --transfer_id=value --accept.auth_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  transfer.id
    string    云硬盘过户记录的ID。
  transfer.links.[N].href
    string    对应的快捷链接。
  transfer.links.[N].rel
    string    快捷链接标记名称。
  transfer.name
    string    云硬盘过户记录的名称
  transfer.volume_id
    string    云硬盘ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "transfer": {
    "id": "cac5c677-73a9-4288-bb9c-b2ebfb547377",
    "links": [
      {
        "href": "https://localhost/v2/firstproject/os-volume-transfer/1",
        "rel": "self"
      },
      {
        "href": "https://localhost/firstproject/os-volume-transfer/1",
        "rel": "bookmark"
      }
    ],
    "name": "first volume transfer",
    "volume_id": "894623a6-e901-4312-aa06-4275e6321cce"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
