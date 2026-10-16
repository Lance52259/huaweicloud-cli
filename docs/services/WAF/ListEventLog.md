# ListEventLog

查询事件日志下载的url

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/event/dump`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    10
```

## 请求示例

```bash
hcloud WAF ListEventLog --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    防护事件下载文件总数
  items.[N].source
    string    文件来源
  items.[N].state
    string    文件状态
  items.[N].description
    string    事件描述
  items.[N].id
    string    文件id
  items.[N].filename
    string    文件名
  items.[N].obsname
    string    文件obs名
  items.[N].tenantid
    string    租户id
  items.[N].start
    integer    统计开始时间
  items.[N].end
    integer    统计截止时间
  items.[N].total
    integer    总计事件数
  items.[N].url
    string    链接
  items.[N].urltimestamp
    integer    更新url时间戳
  items.[N].timestamp
    integer    文件生成时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "系统安全事件日志导出",
      "end": 1694131199000,
      "filename": "security-events-202309.csv",
      "id": "event-export-1001",
      "obsname": "event-logs-bucket/202309",
      "source": "security-center",
      "start": 1693526400000,
      "state": "completed",
      "tenantid": "tenant-8f7e6d5c",
      "timestamp": 1694214000000,
      "total": 1560,
      "url": "https://obs-example.com/event-logs-bucket/202309/security-events-202309.csv?token=xxx",
      "urltimestamp": 1694217600000
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
