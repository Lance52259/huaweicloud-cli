# ListInstancesInfoDiagnosis

获取指定诊断项的诊断结果

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/diagnosis/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RDS ListInstancesInfoDiagnosis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstancesInfoDiagnosis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud RDS ListInstancesInfoDiagnosis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
