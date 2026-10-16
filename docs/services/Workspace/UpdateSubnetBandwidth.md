# UpdateSubnetBandwidth

修改云办公带宽。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    required    string    path    云办公带宽id。
  --bandwidth_name
    optional    string    body    云办公带宽名称。
  --bandwidth_size
    optional    integer    body    云办公带宽大小。
  --charge_mode
    optional    string    body    计费模式
    - wks_bandwidth：按带宽计费。
    - free: 不计费，不支持包周期订购。
    - wks_traffic：按流量计费
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
```

## 请求示例

1. 执行 `hcloud Workspace UpdateSubnetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSubnetBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_name": "value",
    "bandwidth_size": 1,
    "charge_mode": "value",
    "enterprise_project_id": "value"
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSubnetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "job_id": "fa9e41e1-1221-47c3-a43c-67a1271e2093"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
