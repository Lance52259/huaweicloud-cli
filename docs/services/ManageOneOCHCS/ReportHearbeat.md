# ReportHearbeat

接收TenantPMAgent上报的心跳数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/agent-status`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    body    资源nativeId。
  --meta_data.os_arch
    optional    string    body    操作系统类型。
  --meta_data.os_name
    optional    string    body    操作系统名称。
  --meta_data.version
    optional    string    body    Agent版本号。
  --namespace
    optional    string    body    资源类型（SYS.ECS，SYS.SERVER）。
  --status
    optional    string    body    Agent状态。
  --time
    optional    integer    body    Agent端时间戳。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ReportHearbeat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportHearbeat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "value",
    "meta_data": {
      "os_arch": "value",
      "os_name": "value",
      "version": "value"
    },
    "namespace": "value",
    "status": "value",
    "time": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ReportHearbeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_url": "http://ip:port/bucketName/file.name.tar.gz",
  "md5": "1a79a4d60de6718e8e5b326e338ae533",
  "version": "6.5.0"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
