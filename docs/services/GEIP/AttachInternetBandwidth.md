# AttachInternetBandwidth

绑定全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips/{{global_eip_id}}/attach-internet-bandwidth`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_id
    required    string    path    全域弹性公网IP的ID
  --global_eip.internet_bandwidth_id
    required    string    body    全域公网带宽的ID
  --dry_run
    optional    boolean    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP AttachInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP AttachInternetBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "internet_bandwidth_id": "string"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP AttachInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  global_eip
    string    全域弹性公网IP信息
  global_eip.id
    string    全域弹性公网IP的ID
  global_eip.name
    string    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  global_eip.domain_id
    string    - 租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  global_eip.description
    string    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  global_eip.access_site
    string    接入点信息
  global_eip.geip_pool_name
    string    全域弹性公网IP池子名称
  global_eip.isp
    string    全域弹性公网IP所属线路
  global_eip.ip_version
    integer    - 功能说明：全域弹性公网IP的版本
    - 取值范围：4、6
  global_eip.ip_address
    string    IPv4地址
  global_eip.ipv6_address
    string    IPv6地址
  global_eip.freezen
    boolean    是否冻结
  global_eip.freezen_info
    string    冻结原因
  global_eip.polluted
    boolean    是否污染
  global_eip.status
    string    状态
  global_eip.created_at
    string    创建时间
  global_eip.updated_at
    string    更新时间
  global_eip.internet_bandwidth_info
    string    全域公网带宽信息
  global_eip.internet_bandwidth_info.id
    string    全域公网带宽的ID
  global_eip.internet_bandwidth_info.size
    integer    全域公网带宽大小（出云方向）
  global_eip.global_connection_bandwidth_info
    string    全域互联带宽信息
  global_eip.global_connection_bandwidth_info.gcb_id
    string    骨干带宽的ID
  global_eip.global_connection_bandwidth_info.size
    integer    骨干带宽的大小
  global_eip.global_connection_bandwidth_info.gcb_type
    string    骨干带宽类型（城域、区域和大区）
  global_eip.global_connection_bandwidth_info.admin_state
    string    - 功能说明：骨干带宽状态
    - 取值范围：NORMAL 正常、FREEZED 冻结
  global_eip.global_connection_bandwidth_info.sla_level
    string    - 功能说明：网络服务等级
    - 取值范围：Pt - 铂金，Au - 金牌，Ag - 银牌，Cu - 铜牌
  global_eip.global_connection_bandwidth_info.dscp
    integer    线路质量金银铜对应的DSCP值
  global_eip.associate_instance_info
    string    绑定实例的信息
  global_eip.associate_instance_info.region
    string    region
  global_eip.associate_instance_info.quarkVpcEndpoint
    string    quark后端地址
  global_eip.associate_instance_info.project_id
    string    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  global_eip.associate_instance_info.instance_type
    string    支持绑定的实例类型
  global_eip.associate_instance_info.instance_id
    string    实例ID
  global_eip.associate_instance_info.service_type
    string    服务类型
  global_eip.associate_instance_info.service_id
    string    服务id
  global_eip.associate_instance_info.public_border_group
    string    - 功能说明：表示中心站点资源或者边缘站点资源
    - 取值范围：center、边缘站点名称
  global_eip.associate_instance_info.instance_site
    string    绑定实例所在的站点
  global_eip.is_pre_paid
    boolean    是否包周期
  global_eip.tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eip.tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eip.sys_tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eip.sys_tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eip.enterprise_project_id
    string    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip": {
    "access_site": "cn-south-odin",
    "associate_instance_info": null,
    "created_at": "2023-12-12T07:53:59Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen": false,
    "freezen_info": null,
    "geip_pool_name": "cn-south-odin",
    "global_connection_bandwidth_info": null,
    "id": "dad6a045-c939-456c-92f2-3c41b0750260",
    "internet_bandwidth_info": {
      "id": "d916aba2-eb1f-415f-9463-b72dcbf537f8",
      "size": 50
    },
    "ip_address": "10.83.68.72",
    "ip_version": 4,
    "ipv6_address": null,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "geip-981s-0002",
    "polluted": false,
    "status": "idle",
    "tags": [],
    "updated_at": "2023-12-12T08:07:01Z"
  },
  "request_id": "2fee4b49a8fb7b93ed419b9ba7433354"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
