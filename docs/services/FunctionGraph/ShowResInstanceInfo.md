# ShowResInstanceInfo

查询资源实例。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/resource-instances/{{action}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    path    禁用/启用
  --resource_type
    required    string    path    资源类型，此处请填写functions
  --action
    optional    string    body    查询指定action
  --limit
    optional    string    body    每页显示条数
  --matches.[N].key
    optional    string    body    键
  --matches.[N].value
    optional    string    body    值
  --offset
    optional    string    body    查询偏移量
  --sys_tags.[N].key
    optional    string    body    键
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值
  --without_any_tag
    optional    boolean    body    是否通过标签过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph ShowResInstanceInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ShowResInstanceInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "action": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph ShowResInstanceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail.detailId
    string    函数urn
  resources.[N].tags.[N].key
    string    键
  resources.[N].tags.[N].value
    string    值
  resources.[N].sys_tags.[N].key
    string    键
  resources.[N].sys_tags.[N].value
    string    值
  resources.[N].resource_name
    string    资源名称
  total_count
    integer    资源数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "detailId": "urn:fss:{region_id}:xxxx:function:default:test_xxx:latest"
      },
      "resource_id": "34e4516e-e324-412b-914e-c4e568c7d813",
      "resource_name": "test_v2_1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "df5edab8-c458-4a4c-b87b-a4d3b0a757ce"
        }
      ],
      "tags": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
