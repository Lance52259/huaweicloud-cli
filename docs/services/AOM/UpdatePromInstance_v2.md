# UpdatePromInstance

该接口用于修改Prometheus实例。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/aom/prometheus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    required    string    header    企业项目id。
    
    - 更新单个企业项目下实例，填写企业项目id。
  --prom_id
    required    string    body    待修改的普罗实例id。
  --aggr_prometheus_info.[N].id
    optional    string    body    被聚合的账号id。
  --aggr_prometheus_info.[N].name
    optional    string    body    被聚合的账号名称。
  --aggr_prometheus_info.[N].project_id
    optional    string    body    被聚合的账号的projectid。
  --aggr_prometheus_info.[N].prometheusIds.[N]
    optional    array<string>    body    被聚合的账号下的普罗ID列表。
  --prom_limits.compactor_blocks_retention_period
    optional    string    body    指标存储时长，只支持 15天，30天，60天 ，90天
  --prom_name
    optional    string    body    待修改的普罗实例名称，名称不能以下划线或中划线开头和结尾，只含有中文，英文，数字，下划线，中划线，长度1-100。
```

## 请求示例

1. 执行 `hcloud AOM UpdatePromInstance/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdatePromInstance/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggr_prometheus_info": [
      {
        "id": "value",
        "name": "value",
        "project_id": "value",
        "prometheusIds": [
          {}
        ]
      }
    ],
    "prom_id": "value",
    "prom_limits": {
      "compactor_blocks_retention_period": "value"
    },
    "prom_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM UpdatePromInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    普罗实例总数。
  prometheus.[N].prom_name
    string    Prometheus实例名称 名称不能以下划线或中划线开头结尾，只含有中文、英文、数字、下划线、中划线、长度1-100。
  prometheus.[N].prom_id
    string    Prometheus实例id。
  prometheus.[N].prom_type
    string    Prometheus实例类型。
    
    - default：默认普罗实例
    - ECS：Prometheus for ECS
    - CCE：Prometheus for CCE
    - REMOTE_WRITE：Prometheus 通用实例
    - CLOUD_SERVICE：Prometheus for 云服务
    - ACROSS_ACCOUNT：Prometheus for 多账号聚合实例 （暂不支持ACROSS_ACCOUNT类型）
  prometheus.[N].prom_version
    string    Prometheus实例版本号。
  prometheus.[N].prom_create_timestamp
    integer    Prometheus实例创建时间戳。
  prometheus.[N].prom_update_timestamp
    integer    Prometheus实例更新时间戳。
  prometheus.[N].prom_status
    string    Prometheus实例状态。
  prometheus.[N].enterprise_project_id
    string    Prometheus实例所属的企业项目。
  prometheus.[N].project_id
    string    Prometheus实例所属projectId。
  prometheus.[N].is_deleted_tag
    integer    删除标记。
  prometheus.[N].deleted_time
    integer    删除时间。
  prometheus.[N].prom_spec_config.remote_write_url
    string    Prometheus实例remote-write地址。
  prometheus.[N].prom_spec_config.remote_read_url
    string    Prometheus实例remote-read地址。
  prometheus.[N].prom_spec_config.prom_http_api_endpoint
    string    Prometheus实例调用url。
  prometheus.[N].prom_spec_config.dashboard_id
    string    Prometheus实例关联dashboard的dashboard id（目前未使用）。
  prometheus.[N].prom_spec_config.region_id
    string    Prometheus实例所属的region。
  prometheus.[N].cce_spec_config
    string    Prometheus实例所属CCE特殊配置。
  prometheus.[N].prom_limits.compactor_blocks_retention_period
    string    指标存储时长，只支持 15天，30天，60天 ，90天
  prometheus.[N].limits_update_time
    integer    指标存储周期修改时间。
  prometheus.[N].application.app_id
    string    应用id。
  prometheus.[N].application.app_name
    string    应用名称。
  prometheus.[N].application.app_type
    string    应用来源。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "prometheus": [
    {
      "deleted_time": 0,
      "enterprise_project_id": "0",
      "limits_update_time": 0,
      "project_id": "2a4***56cc***7f837***891***c1cf",
      "prom_create_timestamp": 1691718171483,
      "prom_id": "08****2a-8**b-4**5-b**1-d1********79",
      "prom_name": "aom_prometheus",
      "prom_spec_config": {
        "prom_http_api_endpoint": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79",
        "region_id": "cn-****-*",
        "remote_read_url": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79/api/v1/read",
        "remote_write_url": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79/push"
      },
      "prom_type": "CCE",
      "prom_update_timestamp": 1691718171483
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.11016014",
  "error_msg": "prom instance not found",
  "trace_id": ""
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SVCSTG.AMS.4010000",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
