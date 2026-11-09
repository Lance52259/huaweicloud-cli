# MigrateResource

迁移资源到目标企业项目。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`POST /v1.0/enterprise-projects/{{enterprise_project_id}}/resources-migrate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    path    目标企业项目ID，enterprise_project_id为0时表示迁移资源到默认资源组default。注：实际迁移时，会将资源所属的【当前企业项目ID】替换为【目标企业项目ID】，所以不需要指定【当前企业项目ID】。
  --resource_id
    required    string    body    资源ID
  --resource_type
    required    string    body    资源类型
  --associated
    optional    boolean    body    是否关联迁移。目前仅支持ECS关联资源EVS、EIP迁移。
  --project_id
    optional    string    body    项目ID。resource_type为region级别服务时为必选项。
  --region_id
    optional    string    body    资源所属RegionID。迁移OBS服务资源时为必选项。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EPS MigrateResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EPS MigrateResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associated": true,
    "project_id": "string",
    "region_id": "string",
    "resource_id": "string",
    "resource_type": "string"
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EPS MigrateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
