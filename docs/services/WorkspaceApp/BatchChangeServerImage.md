# BatchChangeServerImage

批量修改服务器的镜像。
> - 服务器的镜像和服务器组的镜像不一样时，支持服务器的镜像切换为服务器组的镜像，并且仅允许同等镜像进行切换，例如：同操作系统，免费镜像切换，同源同价的付费镜像切换。如果服务器组的镜像和服务器的镜像为非同等镜像，建议您直接购买新的服务器，删除或者退订老的服务器。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-servers/actions/batch-change-image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    body    镜像id，要求与服务器原有镜像id不相同。
  --image_type
    required    string    body    镜像类型：
    * `gold` - 云市场镜像
    * `public` - 公共镜像
    * `private` - 私有镜像
    * `shared` - 共享镜像
    * `other` - 其他
  --os_type
    required    string    body    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  --image_product_id
    optional    string    body    镜像的产品id，当镜像是市场镜像时候，该字段必传。
  --server_ids.[N]
    optional    array<string>    body    应用服务器id集合。
  --update_access_agent
    optional    boolean    body    是否自动升级hda版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp BatchChangeServerImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp BatchChangeServerImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_id": "35998d9a-14f2-48fc-832b-6fc0074dc8f8",
    "image_product_id": "35998d9a-14f2-48fc-832b-6fc0074dc8f8",
    "image_type": "private",
    "os_type": "windows",
    "server_ids": [
      {}
    ],
    "update_access_agent": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp BatchChangeServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].server_id
    string    服务器ID。
  items.[N].job_id
    string    任务ID。
  items.[N].error_code
    string    失败时的错误码。
  items.[N].error_message
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "error_code": "",
      "error_message": "",
      "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    },
    {
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "job_id": "",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
