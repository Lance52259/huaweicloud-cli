# UpdateProjectQuota

修改资源空间配额。仅支持对接配置租户。最大支持修改1000个配额项。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/vdc/v3.0/projects/01433a32c74a454991aa847eb902c045/quotas"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.1/projects/{{project_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --project.regions.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。VDC创建时指定为bind，不校验，配额修改时默认为modify，长度在1-32之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    可用分区ID，长度在1-128之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在1-64之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    拓展参数，只读参数，长度在1-255之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    可用分区名称，长度在1-255之间，只读参数。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    本级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    本级配额使用量，取值[0,2147483647]，只读参数。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    允许的最大值。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    允许的最小值。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    下级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    下级配额使用量，取值在[0,2147483647]，只读参数。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    配额ID，长度在1-255之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    可用分区状态，包含normal、abnormal等，只读参数。
  --project.regions.[N].cloud_infras.[N].available_zones.[N].type
    optional    string    body    可用分区类型，只读参数，长度在1-512之间。
  --project.regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    资源池ID，长度在1-64之间。
  --project.regions.[N].cloud_infras.[N].clusters.[N].cluster_id
    optional    string    body    集群ID，只读参数。
  --project.regions.[N].cloud_infras.[N].clusters.[N].cluster_name
    optional    string    body    集群名称，只读参数。
  --project.regions.[N].cloud_infras.[N].name
    optional    string    body    资源池区名称，长度在1-512之间，只读参数。
  --project.regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    服务操作参数，取值范围 bind，unbind，modify。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    本级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    本级配额使用量，取值[0,2147483647]，只读参数。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    允许的最大值。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    允许的最小值。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    下级配额上限，取值在[-1,2147483647]。取值为-1时，表示不限配额。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    下级配额使用量，取值在[0,2147483647]，只读参数。
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    配额ID，长度在1-255之间。
  --project.regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    配额服务ID，长度在1-255之间。
  --project.regions.[N].cloud_infras.[N].status
    optional    string    body    资源池状态，包含normal、abnormal等，只读参数。
  --project.regions.[N].cloud_infras.[N].type
    optional    string    body    资源池区类型，长度在1-255之间，只读参数。
  --project.regions.[N].name
    optional    string    body    地域名称，长度在1-512之间，只读参数。
  --project.regions.[N].region_id
    optional    string    body    地域ID，长度在1-32之间。必填参数。
  --project.regions.[N].status
    optional    string    body    地域状态，如normal,只读参数，长度在1-512之间。
  --project.regions.[N].type
    optional    string    body    地域类型，包含private_cloud、public_cloud等，只读参数，长度在1-512之间。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateProjectQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateProjectQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "project": {
      "regions": [
        {
          "action": "value",
          "cloud_infras": [
            {
              "available_zones": [
                {
                  "az_id": "value",
                  "cloud_infra_id": "value",
                  "extend_param": "value",
                  "name": "value",
                  "quotas": [
                    {
                      "action": "value",
                      "resources": [
                        {
                          "local_limit": 1,
                          "local_used": 1,
                          "max": 1,
                          "min": 1,
                          "other_limit": 1,
                          "other_used": 1,
                          "resource": "value"
                        }
                      ],
                      "service_id": "value"
                    }
                  ],
                  "status": "value",
                  "type": "value"
                }
              ],
              "cloud_infra_id": "value",
              "clusters": [
                {
                  "cluster_id": "value",
                  "cluster_name": "value"
                }
              ],
              "name": "value",
              "quotas": [
                {
                  "action": "value",
                  "resources": [
                    {
                      "local_limit": 1,
                      "local_used": 1,
                      "max": 1,
                      "min": 1,
                      "other_limit": 1,
                      "other_used": 1,
                      "resource": "value"
                    }
                  ],
                  "service_id": "value"
                }
              ],
              "status": "value",
              "type": "value"
            }
          ],
          "name": "value",
          "region_id": "value",
          "status": "value",
          "type": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateProjectQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
