# UpdateTemplateGroupCollection

修改转码模板组结合

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/template-collection/transcodings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --collection_id
    required    string    body    模板组集合ID<br/>
  --description
    optional    string    body    模板组集合介绍<br/>
  --name
    optional    string    body    模板组集合名称<br/>
  --template_group_list.[N]
    optional    array<string>    body    模板组列表<br/>
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD UpdateTemplateGroupCollection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateTemplateGroupCollection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "collection_id": "string",
    "description": "string",
    "name": "string",
    "template_group_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD UpdateTemplateGroupCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
