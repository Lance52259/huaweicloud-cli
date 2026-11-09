# ListInternetBandwidths

查询全域公网带宽列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidths`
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
  --access_site
    optional    array    query    根据接入点过滤
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤
  --ext-fields
    optional    array    query    在默认显示字段的基础上追加指定字段
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --id
    optional    array    query    根据资源ID过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name
    optional    array    query    根据名称过滤
  --name_like
    optional    string    query    根据名称模糊匹配
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --size
    optional    array    query    根据全域公网带宽大小过滤
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --status
    optional    array    query    根据资源状态过滤
  --tags
    optional    array    query    根据标签过滤
  --type
    optional    array    query    根据全域公网带宽类型过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListInternetBandwidths --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidths --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "ext-fields": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "name_like": "value",
    "offset": 1,
    "page_reverse": true,
    "size": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "tags": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListInternetBandwidths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  internet_bandwidths.[N].id
    string    全域公网带宽的ID
  internet_bandwidths.[N].name
    string    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  internet_bandwidths.[N].isp
    string    全域弹性公网IP所属线路
  internet_bandwidths.[N].ingress_size
    integer    全域公网带宽大小（入云方向）
  internet_bandwidths.[N].access_site
    string    接入点信息
  internet_bandwidths.[N].size
    integer    全域公网带宽大小（出云方向）
  internet_bandwidths.[N].description
    string    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  internet_bandwidths.[N].charge_mode
    string    计费模式
  internet_bandwidths.[N].ratio_95peak
    integer    增强95保底率
  internet_bandwidths.[N].billing_info
    string    订单信息
  internet_bandwidths.[N].freezen_info
    string    冻结原因
  internet_bandwidths.[N].domain_id
    string    - 租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  internet_bandwidths.[N].status
    string    状态
  internet_bandwidths.[N].geip_count
    integer    全域弹性公网IP个数
  internet_bandwidths.[N].geip_segment_count
    integer    全域弹性公网IP段个数
  internet_bandwidths.[N].created_at
    string    创建时间
  internet_bandwidths.[N].updated_at
    string    更新时间
  internet_bandwidths.[N].is_pre_paid
    boolean    是否包周期
  internet_bandwidths.[N].tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  internet_bandwidths.[N].tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  internet_bandwidths.[N].sys_tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  internet_bandwidths.[N].sys_tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  internet_bandwidths.[N].enterprise_project_id
    string    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  internet_bandwidths.[N].type
    string    全域公网带宽类型
  internet_bandwidths.[N].lock_infos.[N].id
    string    锁id
  internet_bandwidths.[N].lock_infos.[N].resource_type
    string    资源类型
  internet_bandwidths.[N].lock_infos.[N].resource_id
    string    资源id
  internet_bandwidths.[N].lock_infos.[N].scene
    string    场景类型
  internet_bandwidths.[N].lock_infos.[N].source_type
    string    源类型
  internet_bandwidths.[N].lock_infos.[N].source_id
    string    源id
  internet_bandwidths.[N].lock_infos.[N].check_url
    string    check地址
  internet_bandwidths.[N].lock_infos.[N].action
    string    动作类型
  internet_bandwidths.[N].lock_infos.[N].created_at
    string    创建时间
  internet_bandwidths.[N].lock_infos.[N].updated_at
    string    更新时间
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidths": [
    {
      "access_site": "cn-south-odin",
      "charge_mode": "bandwidth",
      "created_at": "2023-06-29T08:25:12Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen_info": null,
      "id": "0a058187-dfb3-46e4-93da-6e7debfe0ff9",
      "ingress_size": 10,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "bandwidth-8dd3",
      "ratio_95peak": 0,
      "size": 1,
      "status": "normal",
      "tags": [],
      "type": "standard",
      "updated_at": "2023-06-29T08:25:12Z"
    },
    {
      "access_site": "cn-south-odin",
      "charge_mode": "bandwidth",
      "created_at": "2023-06-09T06:54:35Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen_info": null,
      "id": "0c5dcd3e-8871-44c3-8619-31a6aa162f7f",
      "ingress_size": 10,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "bandwidth-b5be",
      "ratio_95peak": 0,
      "size": 5,
      "status": "normal",
      "tags": [],
      "type": "standard",
      "updated_at": "2023-06-09T06:54:35Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "0a058187-dfb3-46e4-93da-6e7debfe0ff9"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
