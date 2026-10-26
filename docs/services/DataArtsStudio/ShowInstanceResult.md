# ShowInstanceResult

获取实例结果。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/instances/{{instance_id}}/result`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --instance_id
    required    string    path    projectId
  --limit
    optional    integer    query    每页的记录数，取值范围为0~100。
  --offset
    optional    integer    query    分页偏移量，最小值为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ShowInstanceResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowInstanceResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ShowInstanceResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数量
  resources.[N].sub_rule_id
    string    子规则ID
  resources.[N].sub_instance_instance_id
    string    子规则实例ID
  resources.[N].abnormal_table_status
    string    异常表任务状态 UNSUPPORTED:不支持异常表,READY：准备中,RUNNING：运行中,FAILED：失败,SUCCESS：成功
  resources.[N].results.[N]
    array<object>    结果集
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "resources": [
    {
      "abnormal_table_status": "UNSUPPORTED",
      "results": [
        {
          "名称": "1_database.dqc_test2",
          "总行数": "4",
          "状态": "false"
        }
      ],
      "sub_instance_instance_id": "1012386190718128129",
      "sub_rule_id": "1012386182602149888"
    },
    {
      "abnormal_table_status": "UNSUPPORTED",
      "results": [
        {
          "名称": "1_database.dqc_test2",
          "总行数": "4",
          "状态": "false"
        }
      ],
      "sub_instance_instance_id": "1012386190718128128",
      "sub_rule_id": "1012386182631510017"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
