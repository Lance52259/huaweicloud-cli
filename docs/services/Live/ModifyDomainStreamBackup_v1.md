# ModifyDomainStreamBackup

设置域名主备流功能开关，可支持同一路流推多个，按照先后顺序定优先级，客户可进行流优先级切换

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/domain/stream-backup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --publish_domain
    required    string    body    **参数解释**：
    直播推流域名
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-255]位
    **默认取值**：
    不涉及
  --stream_backup_enable
    required    boolean    body    **参数解释**：
    主备流开关
    **约束限制**：
    不涉及
    **取值范围**：
    - true： 开启主备流功能
    - false：关闭主备流功能
    **默认取值**：
    false
```

## 请求示例

1. 执行 `hcloud Live ModifyDomainStreamBackup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyDomainStreamBackup/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "publish_domain": "value",
    "stream_backup_enable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live ModifyDomainStreamBackup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publish_domain
    string    **参数解释**：
    直播推流域名
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-255]位
    **默认取值**：
    不涉及
  stream_backup_enable
    boolean    **参数解释**：
    主备流开关
    **约束限制**：
    不涉及
    **取值范围**：
    - true： 开启主备流功能
    - false：关闭主备流功能
    **默认取值**：
    false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publish_domain": "live.push.example.com",
  "stream_backup_enable": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
