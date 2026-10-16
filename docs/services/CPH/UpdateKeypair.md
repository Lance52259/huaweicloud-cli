# UpdateKeypair

修改连接云手机的密钥对。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cloud-phone/servers/open-access`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --servers.[N].keypair_name
    required    string    body    密钥对名称。
  --servers.[N].server_id
    required    string    body    云手机服务器ID，不得超过32个字节。
```

## 请求示例

```bash
hcloud CPH UpdateKeypair --cli-profile=profileName --project_id=value --servers.[N].keypair_name=value --servers.[N].server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "server_id": "ae4d231e44d2a4ccf612660a473fe1e3"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "server_id": "2347275010d3440d963d3fcb8931ff55"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
