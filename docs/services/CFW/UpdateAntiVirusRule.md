# UpdateAntiVirusRule

修改反病毒规则

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/anti-virus/rule`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --object_id
    optional    string    body    防护对象ID，为必传参数
  --scan_protocol_configs.[N].action
    optional    integer    body    反病毒动作，0：观察 1：拦截 2：禁用
  --scan_protocol_configs.[N].protocol_type
    optional    integer    body    协议类型，包括0：HTTP、1：SMTP、2： POP3、3：IMAP4、4：FTP、5：SMB、6：恶意访问、7：IM
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW UpdateAntiVirusRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateAntiVirusRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "object_id": "string",
    "scan_protocol_configs": [
      {
        "action": 0,
        "protocol_type": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW UpdateAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    数据id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
