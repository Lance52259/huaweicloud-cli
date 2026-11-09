# CreateInstance

创建边缘实例。单租户默认可创建50个边缘实例。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --server.count
    required    integer    body    边缘实例数量。
  --server.coverage.coverage_level
    required    string    body    区域分布层级，只支持site。
    - site:站点级别。
    
    约束：
    coverage_sites中'site'字段仅支持使用ID(站点ID，通过“查询边缘站点列表”获取)，不支持name。
  --server.coverage.coverage_policy
    required    string    body    区域调度策略，只支持centralize。
    
    - centralize：代表城市集中策略，指定该策略，边缘业务创建时会保证将所有实例都发放在同一个站点。
  --server.coverage.coverage_sites.[N].site
    required    string    body    站点ID。
    具体信息可通过调用“查询边缘站点列表”来查询。
  --server.flavor_ref
    required    string    body    边缘实例的系统规格的ID。
    已上线的规格请使用接口 “查询边缘实例规格列表“ 进行查询。
  --server.image_ref
    required    string    body    边缘实例的系统镜像，需要指定已创建镜像的ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。
    镜像的ID可以从控制台或者参考本文档的“查询边镜像列表”的章节获取。
  --server.name
    required    string    body    边缘资源名称，与边缘实例一一对应。
    取值范围：只能由中文字符、大小写英文字母、数字及中划线、下划线组成，且长度为[1-48]个字符。
  --server.net_config.subnets.[N].id
    required    string    body    边缘子网ID。
  --server.net_config.vpc_id
    required    string    body    边缘网络ID。
  --server.root_volume.size
    required    integer    body    系统盘大小，容量单位为GB，输入大小范围为[40,100]。
  --server.root_volume.volume_type
    required    string    body    边缘实例系统盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  --server.admin_pass
    optional    string    body    如果需要使用密码方式登录边缘实例，可使用adminPass字段指定边缘实例管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。
    密码复杂度要求：
    1. 长度为8-26位。
    2. 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。
    3. 密码不能包含用户名或用户名的逆序。
    4. Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
    说明
    目前边缘实例不支持创建后设置密码，不设置此参数会导致实例创建后无法登录。
  --server.bandwidth.bandwidth_types.[N]
    optional    array<string>    body    带宽类型。
    指定带宽ID，则该参数不生效。
    不指定带宽的情况下，如果当前带宽类型下没有带宽，自动在该带宽类型下创建带宽，有则使用最近创建的带宽。
  --server.bandwidth.ids.[N]
    optional    array<string>    body    指定带宽创建虚拟机,
    指定此参数时，demand中的pool_id和pool_ids不生效。
    约束： ids必须小于等于网卡数量
  --server.bandwidth.sharetype
    optional    string    body    带宽类型，现支持WHOLE类型，即共享带宽，其他类型不支持。
  --server.bandwidth.size
    optional    integer    body    带宽（Mbit/s）。
  --server.coverage.coverage_sites.[N].demands.[N].pool_id
    optional    string    body    弹性公网IP池。
    多线路场景下，将在该弹性公网IP池下创建弹性公网IP。
    > 覆盖规则为省级/大区时不支持指定线路ID创建边缘业务。
  --server.coverage.coverage_sites.[N].demands.[N].pool_ids.[N]
    optional    array<string>    body    线路ID集合。多线路场景下，将在各线路下创建弹性公网IP。
  --server.data_volumes.[N].size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[1,500]。
  --server.data_volumes.[N].volume_type
    optional    string    body    边缘实例数据盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  --server.key_name
    optional    string    body    密钥对名称。
  --server.net_config.subnets.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    - 功能说明：IP地址
    - 约束：
        IP地址不支持“0.0.0.0/0”
        如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
        如果allowed_address_pairs的IP地址为“1.1.1.1/0”，表示关闭源目地址检查开关。
  --server.net_config.subnets.[N].allowed_address_pairs.[N].mac_address
    optional    string    body    MAC地址
  --server.net_config.subnets.[N].ip_address
    optional    string    body    待创建实例器网卡的IP地址，IPv4格式。
    
    约束：
    不填或空字符串，默认在子网（subnet）中自动分配一个未使用的IP作网卡的IP地址。
    若指定IP地址，该IP地址必须在子网（subnet）对应的网段内，且未被使用。
  --server.net_config.subnets.[N].ipv6_bandwidth.bandwidth_type
    optional    string    body    带宽类型。 
    指定带宽ID，则该参数不生效。
    不指定带宽的情况下，如果当前带宽类型下没有带宽，自动在该带宽类型下创建带宽，有则使用最近创建的带宽。
    约束：指定的bandwidth_type必须在对应弹性公网IP类型的allow_share_bandwidth_types中才能使用
  --server.net_config.subnets.[N].ipv6_bandwidth.id
    optional    string    body    IPv6带宽的ID。
  --server.net_config.subnets.[N].ipv6_bandwidth_enable
    optional    boolean    body    是否使用IPv6带宽。
    
    约束：
    - ipv6_enable=true时，有效；
    - 使用IPv6带宽后，优先根据ipv6_bandwidth中配置的带宽，如果ipv6_bandwidth未设置，则使用使用IPv6子网所在Ipv6池的带宽,如果当前IPv6所在池子下面没有带宽，则自动创建带宽
  --server.net_config.subnets.[N].ipv6_enable
    optional    boolean    body    创建实例是否开启IPv6能力。
  --server.os_profile.iam_agency_name
    optional    string    body    委托名称
  --server.security_groups.[N].id
    optional    string    body    边缘实例的安全组，会对边缘实例中配置的网卡生效。需要指定已有安全组的ID。不填写时选择默认安全组
  --server.user_data
    optional    string    body    创建边缘实例过程中注入用户数据。支持注入文本、文本文件或gzip文件。
    更多关于待注入用户数据的信息，请参见《弹性云服务器用户指南 》的“[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)”章节。
  --server.with_prefix
    optional    boolean    body    是否自动添加前缀。
    - with_prefix为false时不拼接IEC前缀
    - with_prefix不传或者传true时拼自动IEC前缀
    
    以name为iec为例：
    不添加前缀时实例名称为：iec
    自动添加前缀实例名称为：IEC-ZS01-iec
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "server": {
      "admin_pass": "string",
      "bandwidth": {
        "bandwidth_types": [
          {}
        ],
        "ids": [
          {}
        ],
        "sharetype": "WHOLE",
        "size": 0
      },
      "count": 0,
      "coverage": {
        "coverage_level": "site",
        "coverage_policy": "centralize",
        "coverage_sites": [
          {
            "demands": [
              {
                "pool_id": "string",
                "pool_ids": [
                  {}
                ]
              }
            ],
            "site": "string"
          }
        ]
      },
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
        "subnets": [
          {
            "allowed_address_pairs": [
              {
                "ip_address": "string",
                "mac_address": "string"
              }
            ],
            "id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848",
            "ip_address": "string",
            "ipv6_bandwidth": {
              "bandwidth_type": "CT_cn_north_shijiazhuang",
              "id": "string"
            },
            "ipv6_bandwidth_enable": true,
            "ipv6_enable": true
          }
        ],
        "vpc_id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
      },
      "os_profile": {
        "iam_agency_name": "string"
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
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
  server_ids.[N]
    array<string>    -
  server_ids.[N]
    array<string>    创建中实例的ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "ff808082720e919801738f0e5eb1727f",
  "server_ids": [
    "fbe3076f-6d30-4ae2-9acf-a6d946ef2702"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
