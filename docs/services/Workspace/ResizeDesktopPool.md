# ResizeDesktopPool

桌面池变更规格。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --product_id
    required    string    body    目标规格产品ID。
  --desktop_ids.[N]
    optional    array<string>    body    桌面id
  --flavor_id
    optional    string    body    产品规格ID。
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --mode
    optional    string    body    是否支持开机状态下执行变更规格操作。固定传值STOP_DESKTOP，如果桌面处于开机状态，会先关机再变更规格。
```

## 请求示例

1. 执行 `hcloud Workspace ResizeDesktopPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ResizeDesktopPool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "flavor_id": "value",
    "handle_type": "value",
    "mode": "value",
    "product_id": "value"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ResizeDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建云桌面总任务id。
  jobs.[N].desktop_id
    string    桌面ID。
  jobs.[N].job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "302baff8-3e19-437e-bab3-a2ba2fd15175",
  "jobs": [
    {
      "desktop_id": "c76be6ed-cdc9-4d00-887a-e08ffec6fd1e",
      "job_id": "10fc637a-286a-49d5-81d8-42c0bec3ecbb"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
