# DetachInstances

将桌面和用户解绑。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/detach`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    optional    array<string>    body    桌面id列表，不能为空。运行状态为【已休眠】的桌面不支持解绑操作。
  --shutoff_after_detach
    optional    boolean    body    解绑后是否关机。
```

## 请求示例

1. 执行 `hcloud Workspace DetachInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DetachInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "shutoff_after_detach": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DetachInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_operation_list.[N].desktop_id
    string    桌面ID。
  failed_operation_list.[N].desktop_name
    string    桌面名称。
  failed_operation_list.[N].error_code
    string    操作失败的错误码。
  failed_operation_list.[N].error_msg
    string    操作失败的原因描述。
  job_id
    string    任务ID,池桌面返回job_id,普通桌面job_id为空。
  success_job_ids.[N]
    array<string>    内部服务操作成功jobId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_operation_list": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
