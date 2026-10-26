# ListInstancesInfoDiagnosis

获取指定诊断项的诊断结果

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/diagnosis/info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --diagnosis
    required    string    query    诊断项
  --engine
    required    string    query    引擎类型
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListInstancesInfoDiagnosis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstancesInfoDiagnosis --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "diagnosis": "value",
    "engine": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListInstancesInfoDiagnosis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diagnosis
    string    诊断项
  instances
    array    实例信息
  instances.id
    string    实例id
  total_count
    integer    实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diagnosis": "high_pressure",
  "instances": [
    {
      "id": "string"
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
