# ApplyOpenapiStack

北向调用场景申请实例。不支持申请操作中包含用户输入组件的服务。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vapp/v3.0/instances`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --OpenApiApplyInstanceRequest
    required    object    body    -
  --count
    optional    integer    body    申请的实例数量，默认为1，最大支持10。
  --description
    optional    string    body    描述，最大长度1024。
  --enterprise_project_id
    optional    string    body    企业项目ID，最大长度256，不传时默认为default。
  --name
    optional    string    body    实例名称。只能由中文、英文字母、数字、中划线、下划线、小数点组成，且以中文或英文字母开头。长度不能超过248个字符。
  --params
    optional    string    body    实例参数信息，JSON结构，最大长度3M。
  --project_id
    optional    string    body    资源空间ID，最大长度36。
  --region_id
    optional    string    body    区域ID，最大长度64。
  --service_type
    optional    string    body    服务类型，最大长度36。
  --start_index
    optional    string    body    起始索引。申请的实例数量为1时不需要传该参数。申请的实例数量大于1时该参数必传，格式为4位数字，范围是0000-9999。示例：0001。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "OpenApiApplyInstanceRequest": "value",
    "count": 1,
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "params": "value",
    "project_id": "value",
    "region_id": "value",
    "service_type": "value",
    "start_index": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
