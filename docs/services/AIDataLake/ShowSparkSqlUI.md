# ShowSparkSqlUI

代理访问运行中SparkSql作业的Spark UI页面。
该接口为同步接口。调用成功返回Spark UI页面内容，根据实际情况可能返回HTML页面、JS/CSS资源、JSON数据等。仅当作业处于运行状态时可访问。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}/spark-ui`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkSqlUI --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"Content-type\" content=\"text/html; charset=utf-8\"/\u003e\n  ...\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv class=\"container\"\u003eSpark UI Page Content\u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "spark_job_starting": {
    "value": {
      "error_code": "AIDataLake.01031201",
      "error_msg": "Spark job 019f91ea-966d-7f38-9c61-3d0307b979d1 is starting",
      "solution_msg": "Please wait for the job to running before accessing Spark UI."
    }
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.01031002",
  "error_msg": "Spark sql 019f8e9f-fea3-7335-8fd4-f91d6727b141不存在",
  "solution_msg": "请检查spark sql 019f8e9f-fea3-7335-8fd4-f91d6727b141是否正确输入"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
