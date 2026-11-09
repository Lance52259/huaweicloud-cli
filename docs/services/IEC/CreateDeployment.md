# CreateDeployment

为方便您的统一管理，以及跨边缘站点管理资源，IEC基于业务场景角度，定义了边缘业务。
边缘业务即为逻辑层面的一套资源管理集合。这里的资源主要是指计算实例，包含实例规格、镜像、硬盘、网络等方面。通过指定计算实例的数量、调度策略以及区域分布等形成一套管理集合。[了解更多](https://support.huaweicloud.com/usermanual-iec/iec_02_0301.html)

创建一个部署计划并执行，即可创建一个边缘业务。

- 边缘业务下实例分布取决于部署计划的实例分布与调度策略。
- 边缘业务下实例名称、规格、镜像等参数取决于部署计划配置计算实例字段。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/deployments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --edgecloud.coverage.coverage_level
    required    string    body    区域分布层级，只支持area/prov/city/site。
    
    - area:大区，用户的资源会在指定大区下发放。
    - prov:省份，用户的资源会在指定省份下发放。
    - city:城市，用户的资源会在指定城市下发放。
    - site:站点级别。
    
    约束：
    
    站点层级，coverage_policy上仅支持'centralize'，coverage_sites中'site'字段仅支持使用ID(站点ID，通过“查询边缘站点列表”获取)，不支持name。
  --edgecloud.coverage.coverage_policy
    required    string    body    区域调度策略，只支持centralize/discrete。
    
    - centralize：代表城市集中策略，指定该策略，边缘业务创建时会保证将所有实例都发放在同一个站点。
    - discrete：代表城市分散，指定该策略，边缘业务创建时，尽量保证所有实例都分散发放在不同站点。
  --edgecloud.coverage.coverage_sites.[N].demands.[N].demand_count
    required    integer    body    站点需要发放的资源(组)总数。 
    > 实际发放实例数量为count*demand_count。
  --edgecloud.coverage.coverage_sites.[N].site
    required    string    body    站点名称。
    具体信息可通过调用“查询边缘站点列表”来查询(注意：本字段区分大小写)。
  --edgecloud.stack.name
    required    string    body    边缘资源组名称。
    取值范围：只能由中文字符、大小写英文字母、数字及中划线、下划线组成，且长度为[1-48]个字符。
  --edgecloud.stack.resources.[N].flavor_ref
    required    string    body    边缘实例的系统规格的ID。
  --edgecloud.stack.resources.[N].image_ref
    required    string    body    待发放边缘实例的系统镜像，需要指定已创建镜像的ID。
    > 镜像的ID可以从控制台或者参考本文档的“查询边镜像列表”的章节获取。
  --edgecloud.stack.resources.[N].name
    required    string    body    边缘实例名称。
    取值范围： 只能由中文字符、英文字母 (大小写)、数字及“_”、“-”、“.” 组成。 创建的边缘实例数量（count字段对应的值）大于1时，为区分不同边缘实例，创建过程中系统会自动在名称后加“-000x”的类似标记。 
    >  华为云边缘实例内部主机名 （hostname）命名规则遵循RFC 952和RFC 1123命名规范，建议使用a-zA-z或0-9以及中划线'-'组成的名称命名，' _' 将在边缘实例内部默认转化为'-'。
  --edgecloud.stack.resources.[N].net_config.nic_num
    required    integer    body    边缘实例绑定的网卡数量。
    
    约束：一台边缘实例最少绑定一张网卡，最多绑定8张网卡。
  --edgecloud.stack.resources.[N].net_config.vpc_id
    required    string    body    边缘网络ID。
    
    约束：
    - 创建边缘业务仅支持使用系统规划的虚拟私有云。
  --edgecloud.stack.resources.[N].root_volume.size
    required    integer    body    系统盘大小，容量单位为GB，输入大小范围为[40,100]。
  --edgecloud.stack.resources.[N].root_volume.volume_type
    required    string    body    边缘实例系统盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  --edgecloud.coverage.coverage_sites.[N].demands.[N].bandwidth_type
    optional    string    body    带宽类型。 如果当前带宽类型下没有带宽，自动在该带宽类型下创建带宽
  --edgecloud.coverage.coverage_sites.[N].demands.[N].ipv6_bandwidth_enable
    optional    boolean    body    使用IPv6带宽。
    边缘实例是否开启IPv6公网访问能力。如果该IPv6线路没有可用的带宽，则创建新的带宽。
  --edgecloud.coverage.coverage_sites.[N].demands.[N].ipv6_bandwidth_type
    optional    string    body    带宽类型。 
    边缘实例开启IPv6访问公网能力后，如果当前带宽类型下没有带宽，自动在该带宽类型下创建带宽
  --edgecloud.coverage.coverage_sites.[N].demands.[N].operator
    optional    string    body    所属运营商。
  --edgecloud.coverage.coverage_sites.[N].demands.[N].pool_id
    optional    string    body    线路ID。
    多线路场景下，将在该线路下创建弹性公网IP。
    > 覆盖规则为省级/大区时不支持指定线路ID创建边缘业务。
  --edgecloud.coverage.coverage_sites.[N].demands.[N].pool_id_v6
    optional    string    body    指定IPv6线路，使用该线路下的子网分配IPv6端口。
    如果该线路下没有关联启用IPv6的子网，则创建新的子网。
  --edgecloud.description
    optional    string    body    描述，缺省值为空字符串。
  --edgecloud.id
    optional    string    body    已有边缘业务ID，该参数用于扩容边缘业务场景。
    >-  id与name不可同时为空，同时有值时部署计划无效；
    - 通过id扩容场景要求区域分布层级与原边缘业务一致；
    - 区域分布层级为站点级的边缘业务不支持扩容。
  --edgecloud.name
    optional    string    body    边缘业务名称。
    取值范围：只能由中文字符、大小写英文字母、数字及中划线、下划线组成，且长度为[1-32]个字符。
  --edgecloud.stack.resources.[N].admin_pass
    optional    string    body    如果需要使用密码方式登录边缘实例，可使用admin_pass字段指定边缘实例管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。
    
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    - Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
    
    >   目前边缘实例不支持创建后设置密码，不设置此参数会导致实例无法登录。
  --edgecloud.stack.resources.[N].bandwidth.sharetype
    optional    string    body    带宽类型，现支持WHOLE类型，即共享带宽，其他类型不支持。
  --edgecloud.stack.resources.[N].bandwidth.size
    optional    integer    body    带宽（Mbit/s）。
  --edgecloud.stack.resources.[N].count
    optional    integer    body    边缘实例数量。
    不传该字段时默认取值为1。
  --edgecloud.stack.resources.[N].data_volumes.[N].size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[1,500]。
  --edgecloud.stack.resources.[N].data_volumes.[N].volume_type
    optional    string    body    边缘实例数据盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  --edgecloud.stack.resources.[N].key_name
    optional    string    body    密钥对名称。
  --edgecloud.stack.resources.[N].net_config.allowed_address_pairs.[N].ip_address
    optional    string    body    - 功能说明：IP地址
    - 约束：
        IP地址不支持“0.0.0.0/0”
        如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
        如果allowed_address_pairs的IP地址为“1.1.1.1/0”，表示关闭源目地址检查开关。
  --edgecloud.stack.resources.[N].net_config.allowed_address_pairs.[N].mac_address
    optional    string    body    MAC地址
  --edgecloud.stack.resources.[N].security_groups.[N].id
    optional    string    body    边缘实例的安全组，会对边缘实例中配置的网卡生效。需要指定已有安全组的ID。不填写时选择默认安全组
  --edgecloud.stack.resources.[N].user_data
    optional    string    body    创建边缘实例过程中注入用户数据。支持注入文本、文本文件或gzip文件。
    更多关于待注入用户数据的信息，请参见《弹性云服务器用户指南 》的“[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)”章节。
  --edgecloud.stack.resources.[N].with_prefix
    optional    boolean    body    是否自动添加名称前缀。
    - with_prefix为false时不拼接IEC前缀
    - with_prefix不传或者传true时拼自动IEC前缀
    
    以name为iec为例：
    不添加前缀时实例名称为：iec-0001
    自动添加前缀实例名称为：IEC-ZS01-iec-0001
    0001为创建边缘业务时根据实例个数自动添加的编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC CreateDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreateDeployment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "edgecloud": {
      "coverage": {
        "coverage_level": "city",
        "coverage_policy": "centralize",
        "coverage_sites": [
          {
            "demands": [
              {
                "bandwidth_type": "string",
                "demand_count": 1,
                "ipv6_bandwidth_enable": true,
                "ipv6_bandwidth_type": "string",
                "operator": "chinamobile",
                "pool_id": "string",
                "pool_id_v6": "string"
              }
            ],
            "site": "wuhan"
          }
        ]
      },
      "description": "this is an edgecloud",
      "id": "string",
      "name": "edgecloud1",
      "stack": {
        "name": "stack1",
        "resources": [
          {
            "admin_pass": "string",
            "bandwidth": {
              "sharetype": "WHOLE",
              "size": 0
            },
            "count": 1,
            "data_volumes": [
              {
                "size": 100,
                "volume_type": "SATA"
              }
            ],
            "flavor_ref": "string",
            "image_ref": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848",
            "key_name": "test-pk1",
            "name": "ecs01",
            "net_config": {
              "allowed_address_pairs": [
                {
                  "ip_address": "string",
                  "mac_address": "string"
                }
              ],
              "nic_num": 2,
              "vpc_id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
            },
            "root_volume": {
              "size": 40,
              "volume_type": "SAS"
            },
            "security_groups": [
              {
                "id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
              }
            ],
            "user_data": "IyEvYmluL2Jhc2gKZWNobyAnc...",
            "with_prefix": true
          }
        ]
      }
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC CreateDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    部署计划ID。
  locations.[N].site_id
    string    站点ID。
  locations.[N].area
    string    所在大区。
  locations.[N].province
    string    所属省份英文名称。
    大小写通用，皆支持
  locations.[N].city
    string    所在城市英文名称。
  locations.[N].operator
    string    所属运营商。
  locations.[N].pool_id
    string    线路ID。多线路场景下，创建的弹性公网IP在该线路下。
  locations.[N].stack_count
    integer    站点需要发放的资源(组)总数。
  locations.[N].city_short_name
    string    城市简称。
  locations.[N].ipv6_enable
    boolean    创建边缘实例是否开启IPv6。
  locations.[N].ipv6_bandwidth_enable
    boolean    创建IPv6边缘实例是否支持公网访问。
  locations.[N].pool_id_v6
    string    IPv6线路ID。IPv6场景下，使用该线路下的子网分配IPv6端口。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "87b9a88c-499d-11eb-8a8a-fa1640495574",
  "locations": [
    {
      "area": "north",
      "city": "xi'an",
      "city_short_name": "",
      "operator": "bgp",
      "pool_id": "5_bgp_edgecloud-site4_0",
      "province": "shaanxi",
      "site_id": "74a75ed3-cfb9-11ea-a0c3-fa1640495574",
      "stack_count": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
