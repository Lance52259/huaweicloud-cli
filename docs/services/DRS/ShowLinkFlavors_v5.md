# ShowLinkFlavors

根据参数不同，可查询实时迁移、实时同步、实时灾备等场景的不同链路的任务规格信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/link-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --engine_type
    optional    string    query    引擎类型。
  --is_multi_write
    optional    boolean    query    灾备类型是否双主灾备。说明：
        - job_type 是cloudDataGuard时，必填，灾备类型是双主灾备时，is_multi_write取值true, 否则为false。
        - job_type 是其他类型时，is_multi_write是非必选参数。
  --job_direction
    optional    string    query    任务方向。取值：
        - up：入云 ，灾备场景时对应本云为备。
        - down：出云，灾备场景时对应本云为主。
        - non-dbs：自建。
  --job_type
    optional    string    query    任务场景。取值：
        - migration：实时迁移。
        - sync：实时同步。
        - cloudDataGuard：实时灾备。
        - subscription：数据订阅。
        - replay：录制回放。
        - verify：校验任务。
        - cdc：CDC任务。
  --net_type
    optional    string    query    网络类型。取值：
        - eip：公网网络。
        - vpc：VPC网络，灾备场景不支持选择VPC网络。
        - vpn：VPN、专线网络。
  --node_type
    optional    string    query    任务实例规格类型。取值：
        - micro：极小规格。
        - small：小规格。
        - medium：中规格。
        - high：大规格。
        - xlarge：超大规格。
        - 2xlarge：极大规格。
```

## 请求示例

1. 执行 `hcloud DRS ShowLinkFlavors/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowLinkFlavors/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": "value",
    "is_multi_write": true,
    "job_direction": "value",
    "job_type": "value",
    "net_type": "value",
    "node_type": "value"
  }
}
```

```bash
hcloud DRS ShowLinkFlavors/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vm_flavor.id
    string    规格id
  vm_flavor.cloud_service_type
    string    云服务类型
  vm_flavor.spec_type_code
    string    规格类型码
  vm_flavor.spec_code
    string    规格码
  volume_flavor.id
    string    规格id
  volume_flavor.cloud_service_type
    string    云服务类型
  volume_flavor.spec_type_code
    string    规格类型码
  volume_flavor.spec_code
    string    规格码
  flow_flavor.id
    string    规格id
  flow_flavor.cloud_service_type
    string    云服务类型
  flow_flavor.spec_type_code
    string    规格类型码
  flow_flavor.spec_code
    string    规格码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_flavor": {
    "cloud_service_type": "hws.service.type.drs",
    "id": "f5dc1c46-9881-43c1-95a3-e00d45a7d2c5",
    "spec_code": "drs.vpc.flow.in.sync",
    "spec_type_code": "hws.resource.type.drs.flow"
  },
  "vm_flavor": {
    "cloud_service_type": "hws.service.type.drs",
    "id": "59ac1c64-b798-4c40-93c2-a24c8514314c",
    "spec_code": "drs.lg.sync",
    "spec_type_code": "hws.resource.type.drs.vm"
  },
  "volume_flavor": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000009",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
