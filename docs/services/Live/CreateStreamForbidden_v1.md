# CreateStreamForbidden

禁止直播推流

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/stream/blocks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    body    流应用名称
  --domain
    required    string    body    推流域名
  --stream_name
    required    string    body    流名称
  --resume_time
    optional    string    body    恢复流时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间，不指定则默认7天，最大禁推为90天
```

## 请求示例

1. 执行 `hcloud Live CreateStreamForbidden/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateStreamForbidden/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_name": "value",
    "domain": "value",
    "resume_time": "value",
    "stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateStreamForbidden/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "禁推参数错误。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
