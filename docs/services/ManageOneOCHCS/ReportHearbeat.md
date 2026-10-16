# ReportHearbeat

接收TenantPMAgent上报的心跳数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/agent-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS ReportHearbeat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportHearbeat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ReportHearbeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
