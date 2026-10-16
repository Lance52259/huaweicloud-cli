# RunRecord

对单条流的实时录制控制接口。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/record/control`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    query    操作行为。
    取值如下：
    - START：对指定流开始录制，必须在直播流已经推送情况下才能正常启动，使用此命令启动录制的直播流如果发生了断流且超出断流时长，就会停止录制，并且重新推流后不会自动启动录制。
    - STOP：对指定流停止录制。
  --app
    required    string    body    应用名
  --publish_domain
    required    string    body    直播推流域名
  --stream
    required    string    body    待启动或停止录制的流名
```

## 请求示例

1. 执行 `hcloud Live RunRecord/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live RunRecord/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app": "value",
    "publish_domain": "value",
    "stream": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud Live RunRecord/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
