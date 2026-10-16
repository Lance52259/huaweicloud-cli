# AddScanJob

根据指定的任务名称、扫描方式、扫描周期、扫描规则组、扫描时间创建扫描任务

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/scan/job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_ids.[N]
    required    array<string>    body    资产ID列表
  --cycle
    required    string    body    扫描周期，日(DAY)，周(WEEK)，月(MONTH)，单次扫描(ONCE)
  --name
    required    string    body    扫描任务名
  --rule_group_ids.[N]
    required    array<string>    body    规则组ID列表
  --open
    optional    boolean    body    是否开启任务
  --start_time
    optional    integer    body    扫描任务开始时间
  --time_zone
    optional    string    body    时区
  --topic_urn
    optional    string    body    主题的唯一资源标识符
  --use_nlp
    optional    boolean    body    是否用nlp
```

## 请求示例

1. 执行 `hcloud DSC AddScanJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC AddScanJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_ids": [
      {}
    ],
    "cycle": "value",
    "name": "value",
    "open": true,
    "rule_group_ids": [
      {}
    ],
    "start_time": 1,
    "time_zone": "value",
    "topic_urn": "value",
    "use_nlp": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC AddScanJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    返回消息
  status
    string    返回状态，如'200','400'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
