# CreatePromInstance

该接口用于新增Prometheus实例。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/aom/prometheus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Prometheus实例所属Region，一般为承载REST服务端点的服务器域名或IP，不同服务不同区域的名称不同。
  --prom_name
    required    string    body    Prometheus实例名称 名称不能以下划线或中划线开头结尾，只含有中文、英文、数字、下划线、中划线、长度1-100。
  --prom_type
    required    string    body    Prometheus实例类型。
    - ECS：Prometheus for ECS
    - CCE：Prometheus for CCE
    - REMOTE_WRITE：Prometheus 通用实例
    - CLOUD_SERVICE：Prometheus for 云服务
    - ACROSS_ACCOUNT：Prometheus for 多账号聚合实例 [（暂不支持ACROSS_ACCOUNT类型）](tag:hws_eu,g42,sbc,OCB,ctc,cmcc,srg,hk_sbc,ctc,DT)
  --aggr_prometheus_info.[N].id
    optional    string    body    被聚合的账号id。
  --aggr_prometheus_info.[N].name
    optional    string    body    被聚合的账号名称。
  --aggr_prometheus_info.[N].project_id
    optional    string    body    被聚合的账号的projectid。
  --aggr_prometheus_info.[N].prometheusIds.[N]
    optional    array<string>    body    被聚合的账号下的普罗ID列表。
  --enterprise_project_id
    optional    string    body    Prometheus实例所属的企业项目。
  --project_id
    optional    string    body    Prometheus实例所属projectId。
  --prom_version
    optional    string    body    Prometheus实例版本号。
```

## 请求示例

1. 执行 `hcloud AOM CreatePromInstance/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreatePromInstance/v2 --skeleton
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
    "enterprise_project_id": "value",
    "project_id": "value",
    "prom_name": "value",
    "prom_type": "value",
    "prom_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM CreatePromInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  prometheus.[N].prom_name
    string    Prometheus实例名称 名称不能以下划线或中划线开头结尾，只含有中文、英文、数字、下划线、中划线、长度1-100。
  prometheus.[N].prom_id
    string    Prometheus实例id。
  prometheus.[N].prom_type
    string    Prometheus实例类型（暂时不支持VPC、KUBERNETES）。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "prometheus": [
    {
      "deleted_time": 0,
      "enterprise_project_id": "0",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
