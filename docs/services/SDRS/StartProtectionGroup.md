# StartProtectionGroup

对某一个保护组的“开启保护”或“重保护”操作。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/server-groups/{{server_group_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    保护组的ID。
  --start-server-group
    required    object    body    标识保护组开始保护操作。目前该参数为空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SDRS StartProtectionGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS StartProtectionGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "start-server-group": "value"
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SDRS StartProtectionGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080826adfae02016ae2d123fc05ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
