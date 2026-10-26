# ImportIp

以excel文件形式导入ip列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/ip/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    optional    file    formData    导入用户文件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ImportIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ImportIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ImportIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ip_list.[N].number
    string    编号。
  ip_list.[N].ip_address
    string    ip地址。
  ip_list.[N].subnet_mask
    string    子网掩码。
  ip_list.[N].error_code
    string    错误码。
  failed_ip_list.[N].number
    string    编号。
  failed_ip_list.[N].ip_address
    string    ip地址。
  failed_ip_list.[N].subnet_mask
    string    子网掩码。
  failed_ip_list.[N].error_code
    string    错误码。
  failed_code
    string    错误码。
  failed_message
    string    错误码。
  total_count
    integer    ip列表数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ip_list": [
    {
      "ip_address": "192.0.0.1",
      "number": "1",
      "subnet_mask": "255.255.255.255"
    },
    {
      "ip_address": "192.0.0.2",
      "number": "2",
      "subnet_mask": "255.255.255.255"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
