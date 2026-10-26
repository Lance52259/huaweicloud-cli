# BatchResourceEnterpriseActions

批量变更企业项目。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/v1.0/batch/enterprise/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --actionRequest.[N].action
    optional    string    body    资源操作
  --actionRequest.[N].cloud_infra_id
    optional    string    body    资源cloudInfraID
  --actionRequest.[N].enterprise_project_id
    optional    string    body    企业项目ID
  --actionRequest.[N].enterprise_project_name
    optional    string    body    企业项目名称
  --actionRequest.[N].project_id
    optional    string    body    资源空间
  --actionRequest.[N].region_id
    optional    string    body    区域ID
  --actionRequest.[N].resource_id
    optional    string    body    资源ID
  --actionRequest.[N].resource_name
    optional    string    body    资源名称
  --actionRequest.[N].resource_type
    optional    string    body    资源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actionRequest": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "enterprise_project_id": "value",
        "enterprise_project_name": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
