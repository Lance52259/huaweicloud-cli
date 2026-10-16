# ApplyDesktopsInternet

开通桌面上网功能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/eips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_size
    required    integer    body    带宽大小，单位Mbit/s。默认1Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  --eip_charge_mode
    required    string    body    eip带宽计费模式
    - TRAFFIC：按流量计费。
    - BANDWIDTH：按带宽计费。
  --eip_type
    required    string    body    支持的类型请参考EIP服务支持的类型。可通过调用如下链接的接口查询，https://support.huaweicloud.com/api-eip/ShowPublicIpType.html。
  --count
    optional    integer    body    需要购买EIP的数量，当desktop_ids为空时需要填，兼容单独购买EIP场景。
  --desktop_ids.[N]
    optional    array<string>    body    需要开通上网功能的桌面id列表。
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
```

## 请求示例

1. 执行 `hcloud Workspace ApplyDesktopsInternet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ApplyDesktopsInternet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_size": 1,
    "count": 1,
    "desktop_ids": [
      {}
    ],
    "eip_charge_mode": "value",
    "eip_type": "value",
    "enterprise_project_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ApplyDesktopsInternet --cli-profile=profileName --cli-jsonInput=request.json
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
