# DisableNotification

禁用证书提醒。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/notification/disable`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N].notice_type.[N]
    optional    array<string>    body    提醒类型，取值如下：
    - CERT_EXPIRING(证书到期)
    - CERT_EXPIRED(证书过期)
  --[N].resource_id
    optional    string    body    资源ID。
```

## 请求示例

1. 执行 `hcloud SCM DisableNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM DisableNotification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "notice_type": [
      {}
    ],
    "resource_id": "value"
  }
}
```

```bash
hcloud SCM DisableNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
