# ShowEdgeCloud

查询边缘业务详情。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/edgeclouds/{{edgecloud_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --edgecloud_id
    required    string    path    边缘业务ID。
```

## 请求示例

```bash
hcloud IEC ShowEdgeCloud --cli-profile=profileName --edgecloud_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    边缘业务ID。
  name
    string    边缘业务名称。
  stacks.[N].name
    string    边缘资源组名称。
    取值范围：只能由中文字符、大小写英文字母、数字及中划线、下划线组成，且长度为[1-48]个字符。
  stacks.[N].resources.[N].name
    string    边缘实例名称。
    取值范围： 只能由中文字符、英文字母 (大小写)、数字及“_”、“-”、“.” 组成。 创建的边缘实例数量（count字段对应的值）大于1时，为区分不同边缘实例，创建过程中系统会自动在名称后加“-000x”的类似标记。 
    >  华为云边缘实例内部主机名 （hostname）命名规则遵循RFC 952和RFC 1123命名规范，建议使用a-zA-z或0-9以及中划线'-'组成的名称命名，' _' 将在边缘实例内部默认转化为'-'。
  stacks.[N].resources.[N].with_prefix
    boolean    是否自动添加名称前缀。
    - with_prefix为false时不拼接IEC前缀
    - with_prefix不传或者传true时拼自动IEC前缀
    
    以name为iec为例：
    不添加前缀时实例名称为：iec-0001
    自动添加前缀实例名称为：IEC-ZS01-iec-0001
    0001为创建边缘业务时根据实例个数自动添加的编号
  stacks.[N].resources.[N].image_ref
    string    待发放边缘实例的系统镜像，需要指定已创建镜像的ID。
    > 镜像的ID可以从控制台或者参考本文档的“查询边镜像列表”的章节获取。
  stacks.[N].resources.[N].flavor_ref
    string    边缘实例的系统规格的ID。
  stacks.[N].resources.[N].admin_pass
    string    如果需要使用密码方式登录边缘实例，可使用admin_pass字段指定边缘实例管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。
    
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    - Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
    
    >   目前边缘实例不支持创建后设置密码，不设置此参数会导致实例无法登录。
  stacks.[N].resources.[N].key_name
    string    密钥对名称。
  stacks.[N].resources.[N].net_config.vpc_id
    string    边缘网络ID。
    
    约束：
    - 创建边缘业务仅支持使用系统规划的虚拟私有云。
  stacks.[N].resources.[N].net_config.nic_num
    integer    边缘实例绑定的网卡数量。
    
    约束：一台边缘实例最少绑定一张网卡，最多绑定8张网卡。
  stacks.[N].resources.[N].net_config.allowed_address_pairs.[N].ip_address
    string    - 功能说明：IP地址
    - 约束：
        IP地址不支持“0.0.0.0/0”
        如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
        如果allowed_address_pairs的IP地址为“1.1.1.1/0”，表示关闭源目地址检查开关。
  stacks.[N].resources.[N].net_config.allowed_address_pairs.[N].mac_address
    string    MAC地址
  stacks.[N].resources.[N].bandwidth.sharetype
    string    带宽类型，现支持WHOLE类型，即共享带宽，其他类型不支持。
  stacks.[N].resources.[N].bandwidth.size
    integer    带宽（Mbit/s）。
  stacks.[N].resources.[N].root_volume.size
    integer    系统盘大小，容量单位为GB，输入大小范围为[40,100]。
  stacks.[N].resources.[N].root_volume.volume_type
    string    边缘实例系统盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  stacks.[N].resources.[N].data_volumes.[N].size
    integer    数据盘大小，容量单位为GB，输入大小范围为[1,500]。
  stacks.[N].resources.[N].data_volumes.[N].volume_type
    string    边缘实例数据盘对应的磁盘类型，需要与站点所提供的磁盘类型相匹配。
  stacks.[N].resources.[N].count
    integer    边缘实例数量。
    不传该字段时默认取值为1。
  stacks.[N].resources.[N].security_groups.[N].id
    string    边缘实例的安全组，会对边缘实例中配置的网卡生效。需要指定已有安全组的ID。不填写时选择默认安全组
  stacks.[N].resources.[N].user_data
    string    创建边缘实例过程中注入用户数据。支持注入文本、文本文件或gzip文件。
    更多关于待注入用户数据的信息，请参见《弹性云服务器用户指南 》的“[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)”章节。
  coverage.coverage_policy
    string    区域调度策略，只支持centralize/discrete。
    
    - centralize：代表城市集中策略，指定该策略，边缘业务创建时会保证将所有实例都发放在同一个站点。
    - discrete：代表城市分散，指定该策略，边缘业务创建时，尽量保证所有实例都分散发放在不同站点。
  coverage.coverage_level
    string    区域分布层级，只支持area/prov/city/site。
    
    - area:大区，用户的资源会在指定大区下发放。
    - prov:省份，用户的资源会在指定省份下发放。
    - city:城市，用户的资源会在指定城市下发放。
    - site:站点级别。
    
    约束：
    
    站点层级，coverage_policy上仅支持'centralize'，coverage_sites中'site'字段仅支持使用ID(站点ID，通过“查询边缘站点列表”获取)，不支持name。
  coverage.coverage_sites.[N].site
    string    站点名称。
    具体信息可通过调用“查询边缘站点列表”来查询(注意：本字段区分大小写)。
  coverage.coverage_sites.[N].demands.[N].demand_count
    integer    站点需要发放的资源(组)总数。 
    > 实际发放实例数量为count*demand_count。
  coverage.coverage_sites.[N].demands.[N].pool_id
    string    线路ID。
    多线路场景下，将在该线路下创建弹性公网IP。
    > 覆盖规则为省级/大区时不支持指定线路ID创建边缘业务。
  coverage.coverage_sites.[N].demands.[N].pool_id_v6
    string    指定IPv6线路，使用该线路下的子网分配IPv6端口。
    如果该线路下没有关联启用IPv6的子网，则创建新的子网。
  coverage.coverage_sites.[N].demands.[N].ipv6_bandwidth_enable
    boolean    使用IPv6带宽。
    边缘实例是否开启IPv6公网访问能力。如果该IPv6线路下没有带宽，则创建新的带宽。
  coverage.coverage_sites.[N].i18n_site
    string    覆盖区域的国际化信息。
  success_num
    integer    边缘业务成功创建的虚拟机数量。
  failed_num
    integer    边缘业务创建失败的虚拟机数量。
  status
    string    边缘业务状态。
  fail_reason.fail_code
    string    错误码
  fail_reason.fail_message
    string    边缘云失败原因列表。包含所边缘云的失败原因。
  edge_regions
    integer    边缘业务支持的边缘区域数目，等同于边缘业务下所有实例的区域数目总和
  description
    string    描述。
  create_at
    string    创建时间。
  update_at
    string    修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "coverage": {
    "coverage_level": "city",
    "coverage_policy": "centralize",
    "coverage_sites": [
      {
        "demands": [
          {
            "demand_count": 1
          }
        ],
        "i18n_site": "西安市",
        "site": "xi'an"
      }
    ]
  },
  "create_at": "2020-12-29T07:26:22.866644Z",
  "edge_regions": 1,
  "failed_num": 1,
  "id": "27101e92-49a7-11eb-8a8a-fa1640495574",
  "name": "edgecloud1",
  "stacks": [
    {
      "id": "2741e55a-49a7-11eb-8a8a-fa1640495574",
      "name": "stack-fo09-xi_a-001",
      "resources": [
        {
          "admin_pass": "******",
          "count": 1,
          "flavor_ref": "c6.large.2",
          "image_ref": "00000000-0000-0000-0000-000000000002",
          "name": "edgeinstance1",
          "net_config": {
            "nic_num": 1,
            "vpc_id": "4a6d9663-475f-11eb-aa7c-fa16406a65c4"
          },
          "root_volume": {
            "size": 100,
            "volume_type": "SATA"
          },
          "security_groups": [
            {
              "id": "153133f5-2b16-11eb-a594-fa16408859a1"
            }
          ],
          "user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiQzOEVORTckaTJ6Li9ibzZMUGlUT3VFVE5KbmxNdC9yMmJSNlhyOC81S3BndWtNU0xhLmhiVlFJNkY3T25sUS5ucVM0SXpmVEhSU0ZHN3lBeHBiakxlNkUwYjE1YjEnIHwgY2hwYXNzd2QgLWU7"
        }
      ]
    }
  ],
  "status": "failed",
  "success_num": 0,
  "update_at": "2020-12-29T07:26:24.728957Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
