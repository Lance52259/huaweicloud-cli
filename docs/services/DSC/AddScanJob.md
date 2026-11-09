# AddScanJob

根据指定的任务名称、扫描方式、扫描周期、扫描规则组、扫描时间创建扫描任务

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/scan/job`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DSC AddScanJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC AddScanJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_ids": [
      {}
    ],
    "cycle": "ONCE",
    "name": "string",
    "open": true,
    "rule_group_ids": [
      {}
    ],
    "start_time": 0,
    "time_zone": "string",
    "topic_urn": "string",
    "use_nlp": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC AddScanJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
