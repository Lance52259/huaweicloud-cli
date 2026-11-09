# ShowGlobalEipSegment

查询全域弹性公网IP段详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}`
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
  --global_eip_segment_id
    required    string    path    全域弹性公网IP段的ID
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ShowGlobalEipSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowGlobalEipSegment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "global_eip_segment_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ShowGlobalEipSegment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  global_eip_segment
    string    全域弹性公网IP段对象
  global_eip_segment.id
    string    全域弹性公网IP段的ID
  global_eip_segment.name
    string    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  global_eip_segment.description
    string    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  global_eip_segment.domain_id
    string    - 租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  global_eip_segment.access_site
    string    接入点信息
  global_eip_segment.geip_pool_name
    string    全域弹性公网IP池子名称
  global_eip_segment.isp
    string    全域弹性公网IP所属线路
  global_eip_segment.ip_version
    integer    - 功能说明：全域弹性公网IP段的版本
    - 取值范围：4、6
  global_eip_segment.cidr
    string    全域公网IP段的cidr
  global_eip_segment.cidr_v6
    string    指定cidr-v6创建
  global_eip_segment.freezen
    boolean    是否冻结
  global_eip_segment.freezen_info
    string    冻结原因
  global_eip_segment.status
    string    状态
  global_eip_segment.created_at
    string    创建时间
  global_eip_segment.updated_at
    string    更新时间
  global_eip_segment.internet_bandwidth
    string    全域公网带宽信息
  global_eip_segment.internet_bandwidth.id
    string    全域公网带宽的ID
  global_eip_segment.internet_bandwidth.size
    integer    全域公网带宽大小（出云方向）
  global_eip_segment.associate_instance
    string    绑定实例的信息
  global_eip_segment.associate_instance.region
    string    region
  global_eip_segment.associate_instance.quarkVpcEndpoint
    string    quark后端地址
  global_eip_segment.associate_instance.project_id
    string    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  global_eip_segment.associate_instance.instance_type
    string    支持绑定的实例类型
  global_eip_segment.associate_instance.instance_id
    string    实例ID
  global_eip_segment.associate_instance.service_type
    string    服务类型
  global_eip_segment.associate_instance.service_id
    string    服务id
  global_eip_segment.associate_instance.public_border_group
    string    - 功能说明：表示中心站点资源或者边缘站点资源
    - 取值范围：center、边缘站点名称
  global_eip_segment.associate_instance.instance_site
    string    绑定实例所在的站点
  global_eip_segment.is_pre_paid
    boolean    是否包周期
  global_eip_segment.tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eip_segment.tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eip_segment.sys_tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eip_segment.sys_tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eip_segment.enterprise_project_id
    string    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "access_site": "cn-south-odin",
    "associate_instance": null,
    "cidr": "215.255.202.192/26",
    "cidr_v6": null,
    "created_at": "2023-12-12T11:41:49Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen": false,
    "freezen_info": null,
    "geip_pool_name": "test_dc_segment",
    "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
    "internet_bandwidth": {
      "id": "1975a0b2-faee-48f5-a0f3-fe1c5586efec",
      "size": 100
    },
    "ip_version": 4,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "geip-48bb",
    "status": "idle",
    "tags": [],
    "updated_at": "2023-12-12T11:41:50Z"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
