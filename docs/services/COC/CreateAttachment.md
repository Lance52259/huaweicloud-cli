# CreateAttachment

上传附件，创建工单（事件单、变更单、问题单）的场景下，如需上传附件，需要先调用该接口将文件上传到obs。上传成功时，该接口将返回文档唯一id。支持文件类型：.jpg,.png,.docx,.txt,.pdf，且文本大小不超10M。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/{{ticket_type}}/attachments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_type
    required    string    path    **参数解释：**
    需要创建的工单类型，此处为固定值incident。此处的ticket_type传递的值为固定值incident，但是创建变更单或者问题单时，如需上传附件使用的依然是此接口。
    **约束限制：**
    不涉及
    **取值范围：**
    固定值incident
    **默认取值：**
    不涉及
  --file
    required    file    formData    **参数解释：**
    需要上传的文件，以表单的形式上传。
    **约束限制：**
    内容为二进制binary文本。支持文件类型：.jpg,.png,.docx,.txt,.pdf，且文本大小不超10M。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud COC CreateAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateAttachment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

```bash
hcloud COC CreateAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    业务code，0 代表业务成功，其他数值代表有错误，详情请见错误码。
  provider_code
    string    服务编码。
  msg
    string    错误信息，code为0，此值为空；code不为0，此处为具体的错误描述。
  data.doc_id
    string    附件唯一id。
  data.doc_name
    string    附件文件名。
  name
    string    **参数解释：**
    附件文件名。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  id
    string    **参数解释：**
    附件唯一id。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "doc_id": "78f86d47-55d6-4e98-ba51-b293ac95bc8a",
    "doc_name": "uploadFile.doc"
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "id": "78f86d47-55d6-4e98-ba51-b293ac95bc8a",
  "name": "uploadFile.doc",
  "provider_code": 49
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": null,
  "error_code": "GOM.00007256",
  "error_msg": "参数错误",
  "provider_code": 49
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
