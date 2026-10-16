# CreateProject

在指定租户中创建单个资源空间。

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
- 请求方式：`POST /rest/vdc/v3.1/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project.name
    required    string    body    资源空间名称，以{region_id}开头，只能由英文字母（不区分大小写）、中文、数字、中划线、下划线或者英文括号组成。长度范围1到64位。
  --project.tenant_id
    required    string    body    VDC ID，长度为1到36位。
  --project.attachment_id
    optional    string    body    附件标识，长度为0到36位。参数已废弃。
  --project.contract_number
    optional    string    body    合同号，长度为0到50位，不能包含“<”和“>”。参数已废弃。
  --project.description
    optional    string    body    资源空间描述，长度为0到255位，不能包含“<”和“>”。
  --project.display_name
    optional    string    body    资源空间别名，不能包含“<”和“>”，长度为0到64位。
  --project.group_id
    optional    string    body    用户组ID。
  --project.is_bind_external_network
    optional    boolean    body    是否绑定租户下分配的外部网络，true表示绑定，false表示不绑定。
  --project.is_shared
    optional    string    body    是否支持共享，true表示支持，false表示不支持。共享VPC的管理员创建VPC和子网并给下级VDC授予访问VPC中网络的权限，当“是否支持共享VPC”选择“是”时，拥有资源空间授权的用户可以使用管理员在该资源空间创建的VPC和子网，达到跨VDC的用户使用同一VPC的能力，使网络资源合理共享，实现更加灵活方便的管理和监控。
  --project.is_support_hws_service
    optional    boolean    body    资源空间是否支持高阶云服务，true表示支持，false表示不支持。
  --project.owner_id
    optional    string    body    责任人ID，长度为0到32位。参数已废弃。
  --project.real_iam_name
    optional    string    body    IAM 保存的资源空间名称。参数已废弃。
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
  --project.vrm_project_id
    optional    integer    body    虚拟资源空间ID，长度为1到36位。参数已废弃。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "project": {
      "attachment_id": "value",
      "contract_number": "value",
      "description": "value",
      "display_name": "value",
      "group_id": "value",
      "is_bind_external_network": true,
      "is_shared": "value",
      "is_support_hws_service": true,
      "name": "value",
      "owner_id": "value",
      "real_iam_name": "value",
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
      ],
      "tenant_id": "value",
      "vrm_project_id": 1
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "project": {
    "id": "xxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
