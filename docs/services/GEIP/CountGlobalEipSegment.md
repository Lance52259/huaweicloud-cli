# CountGlobalEipSegment

查询全域弹性公网IP段个数

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    domain_id
  --access_site
    optional    array    query    根据接入点过滤
  --associate_instance.instance_id
    optional    array    query    根据绑定实例的ID过滤
  --associate_instance.instance_site
    optional    array    query    根据绑定实例所在的站点过滤
  --associate_instance.instance_type
    optional    array    query    根据绑定实例的类型过滤
  --associate_instance.project_id
    optional    array    query    根据绑定实例所属的项目ID过滤
  --associate_instance.public_border_group
    optional    array    query    - 功能说明：根据绑定实例所属的边缘信息过滤
    - 取值范围：center、边缘站点名称
  --associate_instance.region
    optional    array    query    根据绑定实例所属的局点过滤
  --cidr
    optional    array    query    根据分配的CIDR过滤
  --cidr_v6
    optional    array    query    根据分配的IPv6 CIDR过滤
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --freezen
    optional    array    query    根据是否冻结过滤
  --geip_pool_name
    optional    array    query    根据全域弹性公网IP池名称过滤
  --id
    optional    array    query    根据资源ID过滤
  --internet_bandwidth_id
    optional    array    query    根据全域公网带宽的ID过滤
  --internet_bandwidth_is_null
    optional    array    query    根据是否绑定全域公网带宽过滤
  --ip_version
    optional    array    query    根据IP版本过滤
  --isp
    optional    array    query    根据运营商线路过滤
  --name
    optional    array    query    根据名称过滤
  --name_like
    optional    string    query    根据名称模糊匹配
  --status
    optional    array    query    根据资源状态过滤
  --tags
    optional    array    query    根据标签过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP CountGlobalEipSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CountGlobalEipSegment --skeleton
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
    "associate_instance.instance_id": [
      "value1"
    ],
    "associate_instance.instance_site": [
      "value1"
    ],
    "associate_instance.instance_type": [
      "value1"
    ],
    "associate_instance.project_id": [
      "value1"
    ],
    "associate_instance.public_border_group": [
      "value1"
    ],
    "associate_instance.region": [
      "value1"
    ],
    "cidr": [
      "value1"
    ],
    "cidr_v6": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "freezen": [
      "value1"
    ],
    "geip_pool_name": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "internet_bandwidth_id": [
      "value1"
    ],
    "internet_bandwidth_is_null": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "isp": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "name_like": "value",
    "status": [
      "value1"
    ],
    "tags": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP CountGlobalEipSegment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  global_eip_segment
    object    响应对象
  global_eip_segment.count
    integer    全域弹性公网IP段个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "count": 0
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
