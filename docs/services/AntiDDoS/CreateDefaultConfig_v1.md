# CreateDefaultConfig

配置用户的默认防护策略。配置防护策略后，新购买的资源在自动开启防护时，会按照该默认防护策略进行配置。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/antiddos/default-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_type_id
    required    integer    body    应用类型ID，固定值为0
  --cleaning_access_pos_id
    required    integer    body    清洗时访问限制分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
  --enable_L7
    required    boolean    body    是否开启L7层防护，固定值为fasle
  --http_request_pos_id
    required    integer    body    HTTP请求数分段ID，固定值为1
  --traffic_pos_id
    required    integer    body    流量分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
```

## 请求示例

1. 执行 `hcloud AntiDDoS CreateDefaultConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AntiDDoS CreateDefaultConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_type_id": 1,
    "cleaning_access_pos_id": 1,
    "enable_L7": true,
    "http_request_pos_id": 1,
    "traffic_pos_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AntiDDoS CreateDefaultConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    内部错误码
  error_msg
    string    内部错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "10000000",
  "error_msg": "Ok",
  "task_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
