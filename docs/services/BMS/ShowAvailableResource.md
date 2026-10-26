# ShowAvailableResource

查询可用资源

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/available_resource`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    array<string>    query    -
  --check_limit
    optional    array<string>    query    -
  --dec_project_id
    optional    array<string>    query    -
  --expectation
    optional    array<string>    query    -
  --flavor_id
    optional    array<string>    query    -
  --resource_type
    optional    array<string>    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BMS ShowAvailableResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS ShowAvailableResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": [
      "value1"
    ],
    "check_limit": [
      "value1"
    ],
    "dec_project_id": [
      "value1"
    ],
    "expectation": [
      "value1"
    ],
    "flavor_id": [
      "value1"
    ],
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BMS ShowAvailableResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_resource.[N].availability_zone
    string    -
  available_resource.[N].flavors.[N].flavor_id
    string    -
  available_resource.[N].flavors.[N].count
    integer    -
  available_resource.[N].flavors.[N].status
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
