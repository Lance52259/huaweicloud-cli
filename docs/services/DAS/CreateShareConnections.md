# CreateShareConnections

设置共享链接，
用于用户添加共享链接

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/share`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --shared_conn_id
    required    string    body    共享连接ID
  --users.[N].user_id
    required    string    body    用户ID
  --users.[N].user_name
    required    string    body    用户名
  --expired_time
    optional    string    body    过期时间
  --timezone
    optional    string    body    时区
```

## 请求示例

1. 执行 `hcloud DAS CreateShareConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateShareConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "expired_time": "value",
    "shared_conn_id": "value",
    "timezone": "value",
    "users": [
      {
        "user_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateShareConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
