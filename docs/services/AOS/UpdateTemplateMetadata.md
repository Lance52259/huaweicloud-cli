# UpdateTemplateMetadata

更新模板元数据（UpdateTemplateMetadata）

此API用于更新模板元数据

* 此api只支持更新模板描述

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/templates/{{template_name}}/metadata`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --template_name
    required    string    path    模板（Template）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --template_description
    optional    string    body    模板的描述。可用于客户识别自己的模板
  --template_id
    optional    string    body    模板的唯一ID，由模板服务随机生成
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOS UpdateTemplateMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS UpdateTemplateMetadata --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "template_description": "string",
    "template_id": "string"
  },
  "path": {
    "project_id": "value",
    "template_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOS UpdateTemplateMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
