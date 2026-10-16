# CinderCreateVolumeTransferV3

指定云硬盘来创建云硬盘过户记录，创建成功后，会返回过户记录ID以及身份认证密钥。
云硬盘在过户过程中的状态变化如下：创建云硬盘过户后，云硬盘状态由“available”变为“awaiting-transfer”。当云硬盘过户被接收后，云硬盘状态变为“available”。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/os-volume-transfer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --transfer.name
    required    string    body    云硬盘过户记录的名称。最大支持255个字节。
  --transfer.volume_id
    required    string    body    云硬盘ID。
    
    通过[查询所有云硬盘详情](https://support.huaweicloud.com/api-evs/evs_04_3033.html)获取。
```

## 请求示例

```bash
hcloud EVS CinderCreateVolumeTransferV3 --cli-profile=profileName --project_id=value --transfer.name=value --transfer.volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  transfer.auth_key
    string    云硬盘过户的身份认证密钥。
  transfer.created_at
    string    云硬盘过户记录的创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  transfer.id
    string    云硬盘过户记录的ID。
  transfer.links.[N].href
    string    对应的快捷链接。
  transfer.links.[N].rel
    string    快捷链接标记名称。
  transfer.name
    string    云硬盘过户记录的名称。
  transfer.volume_id
    string    云硬盘ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "transfer": {
    "auth_key": "9266c59563c84664",
    "created_at": "2015-02-25T03:56:53.081642",
    "id": "1a7059f5-8ed7-45b7-8d05-2811e5d09f24",
    "links": [
      {
        "href": "https://localhost/v2/firstproject/os-volume-transfer/3",
        "rel": "self"
      },
      {
        "href": "https://localhost/firstproject/os-volume-transfer/3",
        "rel": "bookmark"
      }
    ],
    "name": "first volume",
    "volume_id": "c86b9af4-151d-4ead-b62c-5fb967af0e37"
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
