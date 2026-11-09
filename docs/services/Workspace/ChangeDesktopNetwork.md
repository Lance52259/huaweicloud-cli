# ChangeDesktopNetwork

切换桌面vpc、子网、ip、安全组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/desktops/{{desktop_id}}/networks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --security_group_ids.[N]
    required    array<string>    body    安全组ID列表。
  --private_ip
    optional    string    body    指定私有IP地址。
  --subnet_id
    optional    string    body    待切换子网的ID。选填。如果要修改网络，该字段必传
  --vpc_id
    optional    string    body    待切换VPC的ID。选填。如果要修改网络，该字段必传
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ChangeDesktopNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeDesktopNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "private_ip": "string",
    "security_group_ids": [
      {}
    ],
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ChangeDesktopNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
