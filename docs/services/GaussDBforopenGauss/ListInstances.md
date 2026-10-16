# ListInstances

查询数据库实例列表/查询实例详情

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --charge_mode
    optional    string    query    计费模式。
    
    取值范围： 
    
    postPaid：后付费，即按需付费。
    
    prePaid：预付费，即包年/包月。
  --datastore_type
    optional    string    query    数据库类型，区分大小写。
    
    - GaussDB
  --id
    optional    string    query    实例ID。
    
    “\*”为系统保留字符，如果id是以“\*”起始，表示按照\*后面的值模糊匹配，否则，按照id精确匹配查询。不能只传入“\*”。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100
  --name
    optional    string    query    实例名称。
    
    “\*”为系统保留字符，如果name是以“\*”起始，表示按照\*后面的值模糊匹配，否则，按照name精确匹配查询。不能只传入“\*”。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --subnet_id
    optional    string    query    子网的网络ID信息。
    
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --tags
    optional    array<string>    query    根据实例标签键值对进行查询。
    
    {key}表示标签键，不可以为空或重复。最大长度127个unicode字符。key不能为空或者空字符串，不能为空格，使用之前先trim前后半角空格。不能包含+/?#&=,%特殊字符。
    
    {value}表示标签值，可以为空。最大长度255个unicode字符，使用之前先trim 前后半角空格。不能包含+/?#&=,%特殊字符。
    
    如果value为空，则表示any_value（查询任意value）。
    
    如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，最多包含10组。
  --type
    optional    string    query    按照实例类型查询。目前仅支持取值“Enterprise”（区分大小写），对应分布式实例（企业版）。当前支持取值"Ha"（区分大小写），对应主备式实例。
  --vpc_id
    optional    string    query    虚拟私有云ID。
    
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "tags": [
      "value1"
    ],
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    创建的实例名称。
  instances.[N].status
    string    实例状态。
    
    取值：
    
    值为“BUILD”，表示实例正在创建。
    
    值为“ACTIVE”，表示实例正常。
    
    值为“FAILED”，表示实例异常。
    
    值为“FROZEN”，表示实例冻结。
    
    值为“EXPANDING”，表示实例正在扩容CN或DN。
    
    值为“REBOOTING”，表示实例正在重启。
    
    值为“UPGRADING”，表示实例正在升级。
    
    值为“RESTORING”，表示实例正在恢复。
    
    值为“BACKING UP”，表示实例正在进行备份。
    
    值为“REDUCING REPLICATION”，表示实例正在降副本。
    
    值为“STORAGE FULL”，表示实例磁盘空间满。
  instances.[N].private_ips.[N]
    array<string>    实例内网IP地址列表。分布式CN所在的弹性云服务器创建成功后该值存在，主备版DN所在的弹性云服务器创建成功后该值存在，其他情况下为空字符串。
  instances.[N].public_ips.[N]
    array<string>    实例外网IP地址列表。绑定弹性公网IP后，该值不为空。
  instances.[N].port
    integer    数据库端口号。GaussDB 数据库端口设置范围为1024~39998（其中2378,2379,2380,4999,5000,5999,6000,6001,8097,8098,20049,20050,21731,21732被系统占用不可设置）。
    
    当不传该参数时，默认端口如下：8000。
  instances.[N].type
    string    实例类型，取值为 "enterprise"，对应于分布式实例（企业版）。取值为"Ha"，对应于主备版实例。
  instances.[N].ha.consistency
    string    数据库一致性类型，分布式模式实例仅有。取值为“strong”、“eventual”，分别表示强一致性、最终一致性。
  instances.[N].ha.replication_mode
    string    备机同步参数。  取值：非空。  GaussDB为 “sync”
    说明：
    “sync”为同步模式。
  instances.[N].replica_num
    integer    实例副本数。
  instances.[N].region
    string    实例所在区域。
  instances.[N].datastore.type
    string    数据库引擎。
  instances.[N].datastore.version
    string    数据库大版本。
  instances.[N].datastore.complete_version
    string    数据库小版本。
  instances.[N].datastore.hotfix_versions
    string    数据库已升级的热补丁版本，当数据库热补丁升级成功后，该值不为空。
  instances.[N].datastore.target_version
    string    数据库正在升级的目标版本。
  instances.[N].datastore.hotfix_finished_times.[N]
    array<string>    热补丁升级完成时间列表。
    
    热补丁升级完成时间，格式为“yyyy-mm-dd hh:mm:ss timezone”。
    
    其中timezone是指时区。
  instances.[N].created
    string    创建时间，格式为“yyyy-mm-dd hh:mm:ss timezone”。
    
    其中timezone是指时区。
    
    说明：创建时该值为实例下发创建的时间，创建完成后，该值为创建完成时间。
  instances.[N].updated
    string    更新时间，格式与“created”字段对应格式完全相同。
    
    说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  instances.[N].db_user_name
    string    默认用户名。
  instances.[N].vpc_id
    string    虚拟私有云ID。
  instances.[N].subnet_id
    string    子网的网络ID信息。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].flavor_ref
    string    规格码。参考[表1](https://support.huaweicloud.com/api-opengauss/opengauss_api_0037.html#opengauss_api_0037__ted9b9d433c8a4c52884e199e17f94479)中GaussDB 的“规格编码”列内容获取。
  instances.[N].flavor_info.vcpu
    integer    cpu核数。
  instances.[N].flavor_info.mem
    integer    内存大小。
  instances.[N].volume.type
    string    磁盘类型。
  instances.[N].volume.size
    integer    磁盘大小。
  instances.[N].switch_strategy
    string    数据库切换策略。取值为“reliability”或“availability”，分别对应于可靠性优先和可用性优先。
    若创建时没有选择切换策略，则不予显示。
  instances.[N].backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    
    当前时间指UTC时间。
  instances.[N].backup_strategy.keep_days
    integer    已生成的备份文件可以保存的天数。
    
    取值范围：1～732。
  instances.[N].maintenance_window
    string    可维护时间窗，为UTC时间。
  instances.[N].nodes.[N].id
    string    节点ID。
  instances.[N].nodes.[N].name
    string    节点名称。
  instances.[N].nodes.[N].role
    string    节点类型，取值为“master”、“slave”，分别对应于主节点、备节点。
  instances.[N].nodes.[N].status
    string    节点状态。
  instances.[N].nodes.[N].availability_zone
    string    可用区。
  instances.[N].nodes.[N].private_ip
    string    节点内网IP。分布式实例类型下该参数仅针对CN节点有效，主备版实例类型下该参数对所有节点有效，且在弹性云服务器创建成功后参数值存在。
  instances.[N].nodes.[N].public_ip
    string    绑定的外网IP。分布式实例类型下该参数仅针对CN节点有效，主备版实例类型下该参数对所有节点有效，且在弹性云服务器创建成功并绑定弹性公网IP后参数值存在。
  instances.[N].enterprise_project_id
    string    企业项目标签ID。非企业项目账号的实例，企业项目默认0。
  instances.[N].instance_mode
    string    basic为基础版 ，enterprise为企业版。
  instances.[N].disk_encryption_id
    string    磁盘加密密钥ID。只有创建磁盘加密实例才会显示该参数。
  instances.[N].charge_info.charge_mode
    string    计费模式。
    
    取值范围：
    
    postPaid：后付费，即按需付费。
    
    prePaid：预付费，即包年/包月。
  instances.[N].time_zone
    string    时区。
  instances.[N].tags.[N].key
    string    标签键。
  instances.[N].tags.[N].value
    string    标签值。
  instances.[N].backup_used_space
    string    备份空间使用量，单位KB。
  total_count
    integer    总记录数 。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"instances\": [\n        {\n            \"id\": \"b331ed66cc3249f78bc20737308c01f4in14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"gauss-9e88\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"consistency\": \"strong\",\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"1.3\"\n            },\n            \"created\": \"2021-01-15 01:46:40 UTC\",\n            \"updated\": \"2021-01-15 02:05:03 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 120\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"02ebf757aaf94074855f49cc6e0e4712no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"0a87b8ecbfeb46aba1409cfc0f0d5c34no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2d9fec1ab3834936b074d63acf48b1f2no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"48bb08a2d635435891ac0caa1c0bf2e3no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"5df830f652204827ada32f8bc28b107eno14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"8a97a246cee841b38c5b47290d4c9c38no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"8c1a3f8eecca4d9e9974a868bb6dd942no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"9bd0c80b8a684cc9bd7d99dd5adffb07no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"9e2a3cd541e249d4af5aa57c5d3a7f39no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_2\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b046d28989ec4ae5a1a9ab20fe65f248no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_2\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b614cc12fd3742dbb230245f88a7bf00no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"caba8e88c3c84ae58202f1f589490611no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.28.81 / 192.168.27.52 / 192.168.16.253\"\n            ],\n            \"public_ips\": [],\n            \"replice_num\": 3,\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"prePaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"19:00-20:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"disk_encryption_id\": \"24ae42b5-4009-4ea2-b66a-0b211e424dab\",\n            \"enterprise_project_id\": \"6e76681b-a2f5-4c5f-97c5-ba4fd3c0dfb2\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"order_id\": \"CS2101150917EUW8N\",\n            \"backup_used_space\": \"37846\"\n        },\n        {\n            \"id\": \"226b4afcfcc84c86bf1b9cb345d3b00fin14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-ad53-2C3D\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"consistency\": \"strong\",\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"1.3\"\n            },\n            \"created\": \"2021-01-08 09:18:27 UTC\",\n            \"updated\": \"2021-01-14 13:25:03 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 120\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"07538a1def584cee99e2a5685eeab36ano14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"21f41baba1e2454f82331b7cb5aeabe5no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2909771a3b3e4e3998f9388e77d22391no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2bd9a90a5da242a6b0743a7f597f6106no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"77092f1dadb74d3ea13d28269cdd3590no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"a46bfaa6d5a24355a60fce7432b964cano14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"aa5277736f3844e2a7adeb9de529e2b1no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b1d798e4ea7344dfa95032984bc6cfd7no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b9a46540186f4c0781eabaa2a79594cbno14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"d283813030364060ab64371d50294977no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"eb7bce29b2284cd290405eaddc1b1a1eno14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"FAILED\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.30.44 / 192.168.29.231\"\n            ],\n            \"public_ips\": [\n                \"10.154.217.248\"\n            ],\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"prePaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"18:00-19:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"order_id\": \"CS21010817315KY81\",\n            \"backup_used_space\": \"55824\"\n        },\n        {\n            \"id\": \"706c65c3dd7d497ab16f5b3a113690abin14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-7362\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"1.2\"\n            },\n            \"created\": \"2020-12-23 03:21:41 UTC\",\n            \"updated\": \"2021-01-15 02:32:13 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 80\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"25b7f16ee4084b7884d52f1bdfab4e68no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"ad6f02f31744422fa8ce487e81c9e7afno14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b30c56582bf44a548e3bb5b5af6c4773no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"f79ea0600cba42b2888bd9bd67e52a79no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.26.70\"\n            ],\n            \"public_ips\": [],\n            \"replice_num\": 3,\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"postPaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"16:00-17:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"backup_used_space\": \"2808436\"\n        },\n        {\n            \"id\": \"4ad42d079a3948d88c28d6236211b21ein14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-4336\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"1.2\"\n            },\n            \"created\": \"2020-12-03 14:28:53 UTC\",\n            \"updated\": \"2021-01-14 13:20:10 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 40\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"254dbda6f03643519ad64b39481bd11cno14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"6ad76d4db26443c2a93b280739a31558no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"9fdebf821bdf444a8689b19c0ff588ceno14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"FAILED\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"dd64bdbc02a542d88823b1582f772d25no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"de3c41461045466faf6c2b96eb709540no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.30.93 / 192.168.29.232\"\n            ],\n            \"public_ips\": [],\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"postPaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"18:00-19:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"basic\",\n            \"time_zone\": \"UTC+08:00\",\n            \"backup_used_space\": \"4337430\"\n        }\n    ],\n    \"total_count\": 4"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
