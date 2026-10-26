# ShowScanJobs

查询扫描任务列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/scan/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    optional    string    query    内容
  --end_time
    optional    string    query    预留，待启用
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
  --start_time
    optional    string    query    预留，待启用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DSC ShowScanJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowScanJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "content": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC ShowScanJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    string    任务ID
  tasks.[N].name
    string    任务名称
  tasks.[N].rule_groups.[N]
    array<string>    任务使用的规则组
  tasks.[N].cycle
    string    任务执行方式
  tasks.[N].status
    string    任务当前状态
  tasks.[N].last_run_time
    integer    任务上一次执行时间
  tasks.[N].create_time
    integer    任务创建时间
  tasks.[N].last_scan_risk
    string    任务上一次扫描风险等级结果
  tasks.[N].use_nlp
    boolean    是否使用了NLP进行扫描
  tasks.[N].open
    boolean    任务开启状态
  tasks.[N].topic_urn
    string    SMN服务通知主题
  tasks.[N].start_time
    integer    任务启动时间
  total
    integer    任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "create_time": 1630982438506,
      "cycle": "ONCE",
      "id": "xxxxxxx",
      "last_run_time": 1634612489173,
      "last_scan_risk": "HIGH",
      "name": "ScanDemo",
      "open": true,
      "rule_groups": [
        "PCI"
      ],
      "start_time": 1630983532673,
      "status": "FINISHED",
      "topic_urn": "",
      "use_nlp": false
    }
  ],
  "total": 1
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
