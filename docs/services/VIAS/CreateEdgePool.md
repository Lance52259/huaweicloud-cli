# CreateEdgePool

创建边缘资源池

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    边缘池名称。只能由小写字母（a～z）、数字（0～9）、中划线（-）组成，长度范围为[4，32]。需以小写字母开头，以小写字母或数字结尾。
  --nodes.[N]
    required    array<string>    body    ief边缘节点数组
  --description
    optional    string    body    作业的描述
  --ief_service_instance_id
    optional    string    body    IEF的铂金版实例ID
```

## 请求示例

1. 执行 `hcloud VIAS CreateEdgePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS CreateEdgePool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ief_service_instance_id": "value",
    "name": "value",
    "nodes": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VIAS CreateEdgePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    创建出的边缘池ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
