# ResizeDesktop

变更云桌面规格，只支持变更CPU和内存，不支持变更磁盘，不支持同规格互相变更。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --mode
    required    string    body    是否支持开机状态下执行变更规格操作。固定传值STOP_DESKTOP，如果桌面处于开机状态，会先关机再变更规格。
  --product_id
    required    string    body    套餐id。批量变更时，则变更为同一规格的虚拟机。
  --auto_placement
    optional    string    body    是否自动放置，专属主机桌面变更规格时使用，默认是off关闭自动放置，on表示开启自动放置。
  --desktop_pool_id
    optional    string    body    桌面池id。
  --desktops.[N].desktop_id
    optional    string    body    桌面ID。
```

## 请求示例

1. 执行 `hcloud Workspace ResizeDesktop --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ResizeDesktop --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_placement": "value",
    "desktop_pool_id": "value",
    "desktops": [
      {
        "desktop_id": "value"
      }
    ],
    "mode": "value",
    "product_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ResizeDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    API响应基类，用于老接口200响应，对文档不呈现。
  
    object    -
  jobs.[N]
    array<string>    变更桌面规格Job响应。
  job_id
    string    变更规格任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "c566b960-69d1-44ec-9397-2172fdd01xxx",
  "jobs": [
    {
      "desktop_id": "c566b960-69d1-44ec-9397-2172fdd015d9",
      "job_id": "41162624-ba52-42f3-bdda-15c6d345ff60"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
