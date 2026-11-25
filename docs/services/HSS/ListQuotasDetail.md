# ListQuotasDetail

查询配额详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/billing/quotas-detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --category
    optional    string    query    **参数解释**:
    类别
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下两种：
    - host_resource：主机
    - container_resource：容器
    - container_wtp_resource：容器网页防篡改
    
    **默认取值**:
    不涉及
  --charging_mode
    optional    string    query    **参数解释**：
    收费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle ：包年/包月。
    - on_demand ：按需。
    
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --host_id_list
    optional    array<string>    query    **参数解释**:
    服务器ID列表
    **约束限制**:
    不涉及
    **取值范围**:
    单个服务器ID字符长度1-64位
    批量查询服务器ID个数1-100个
    采用逗号分割
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --quota_status
    optional    string    query    **参数解释**:
    配额状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下三种：
    - normal ： 正常
    - expired ：过期
    - freeze ：冻结
    
    **默认取值**:
    不涉及
  --resource_id
    optional    string    query    **参数解释** :
    HSS配额的资源ID
    **约束限制** :
    不涉及
    **取值范围** :
    字符长度1-128位
    **默认取值** :
    不涉及
  --used_status
    optional    string    query    **参数解释**:
    使用状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下两种：
    - idle ：空闲的
    - used ：使用中
    
    **默认取值**:
    不涉及
  --version
    optional    string    query    **参数解释**：
    主机开通的版本
    **约束限制**:
    不涉及
    **取值范围**：
    包含如下7种输入。
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    - hss.version.container.wtp：容器网页防篡改增值项。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListQuotasDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListQuotasDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "charging_mode": "value",
    "enterprise_project_id": "value",
    "host_id_list": [
      "value1"
    ],
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "quota_status": "value",
    "resource_id": "value",
    "used_status": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListQuotasDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  packet_cycle_num
    integer    **参数解释**：
    包周期配额数
    **取值范围**：
    0到10000000
  on_demand_num
    integer    **参数解释**：
    按需配额数
    **取值范围**：
    0到10000000
  used_num
    integer    **参数解释**：
    已使用配额数
    **取值范围**：
    0到10000000
  idle_num
    integer    **参数解释**：
    空闲配额数
    **取值范围**：
    0到10000000
  normal_num
    integer    **参数解释**：
    正常配额数
    **取值范围**：
    0到10000000
  expired_num
    integer    **参数解释**：
    过期配额数
    **取值范围**：
    0到10000000
  create_time
    integer    **参数解释**：
    创建时间
    **取值范围**：
    0到9223372036854775807
  freeze_num
    integer    **参数解释**：
    冻结配额数
    **取值范围**：
    0到10000000
  quota_statistics_list.[N].version
    string    **参数解释**：
    资源规格编码
    **取值范围**：
    包含如下6种。
    - hss.version.basic：基础版。
    - hss.version.advanced：专业版。
    - hss.version.enterprise：企业版。
    - hss.version.premium：旗舰版。
    - hss.version.wtp：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    - hss.version.container.wtp：容器网页防篡改增值项。
  quota_statistics_list.[N].total_num
    integer    **参数解释**：
    配额总数
    **取值范围**：
    0到10000000
  total_num
    integer    **参数解释**：
    配额总数
    **取值范围**：
    0到10000000
  data_list.[N].resource_id
    string    **参数解释** :
    HSS配额的资源ID
    **取值范围** :
    字符长度1-128位
  data_list.[N].version
    string    **参数解释**：
    资源规格编码
    **取值范围**：
    包含如下6种。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    - hss.version.container.wtp：容器网页防篡改增值项。
  data_list.[N].quota_status
    string    **参数解释**：
    配额状态
    **取值范围**：
    包含如下3种。
    - normal : 正常
    - expired : 已过期
    - freeze : 已冻结
  data_list.[N].used_status
    string    **参数解释**：
    使用状态
    **取值范围**：
    包含如下2种。
    - idle : 空闲
    - used : 使用中
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].charging_mode
    string    **参数解释**：
    计费模式
    **取值范围**:
    - packet_cycle ：包周期。
    - on_demand ：按需。
  data_list.[N].tags.[N].key
    string    **参数解释**：
    键
    **取值范围**:
    最大长度128个unicode字符。 key不能为空
  data_list.[N].tags.[N].value
    string    **参数解释**：
    值
    **取值范围**:
    最大长度255个unicode字符。
  data_list.[N].expire_time
    integer    **参数解释**：
    过期时间
    **取值范围**:
    -1到9223372036854775807，-1表示没有到期时间
  data_list.[N].create_time
    integer    **参数解释**：
    创建时间
    **取值范围**:
    0到9223372036854775807
  data_list.[N].shared_quota
    string    **参数解释**：
    是否共享配额
    **取值范围**:
    - shared：共享的
    - unshared：非共享的
  data_list.[N].enterprise_project_id
    string    **参数解释**:
    主机所属的企业项目ID。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
    **取值范围**:
    字符长度1-256位
  data_list.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "charging_mode": "packet_cycle",
      "expire_time": -1,
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "zhangxiaodong2",
      "quota_status": "normal",
      "resource_id": "af4d08ad-2b60-4916-a5cf-8d6a23956dda",
      "shared_quota": "shared",
      "tags": [
        {
          "key": "服务",
          "value": "HSS"
        }
      ],
      "used_status": "used",
      "version": "hss.version.wtp"
    }
  ],
  "expired_num": 0,
  "freeze_num": 0,
  "idle_num": 20,
  "normal_num": 60,
  "on_demand_num": 0,
  "packet_cycle_num": 60,
  "quota_statistics_list": [
    {
      "total_num": 8,
      "version": "hss.version.basic"
    }
  ],
  "total_num": 60,
  "used_num": 40
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
