# BatchDeleteMessageDiagnosisReports

批量删除消息积压诊断报告

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --report_id_list.[N]
    required    array<string>    body    待删除report id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "report_id_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka BatchDeleteMessageDiagnosisReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].success
    boolean    报告删除结果
  results.[N].id
    string    报告ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": "0e35a9f4-e75d-4fd6-b230-280860f666f7",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
