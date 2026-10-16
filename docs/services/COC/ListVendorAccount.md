# ListVendorAccount

查询所有云厂商（阿里云、AWS、Azure和HCS等）账号信息。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/vendor-account`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    分页查询每页显示的条目数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1-500范围。
    **默认取值：**
    不涉及。
  --account_id
    optional    string    query    **参数解释：**
    供应商的账户ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --account_name
    optional    string    query    **参数解释：**
    账户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --marker
    optional    string    query    **参数解释：**
    分页参数，上一页请求最后一个id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    string    query    **参数解释：**
    分页查询偏移量，表示从此偏移量开始查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-2147483647。
    **默认取值：**
    0。
  --vendor
    optional    string    query    **参数解释：**
    供应商。
    **约束限制：**
    不涉及。
    **取值范围：**
    - RMS： 华为云。
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - VMWARE：VMware。
    - OPENSTACK：openstack云平台。
    - HCS：Huawei Cloud Stack。
    - OTHER：其他云厂商。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ListVendorAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListVendorAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "account_id": "value",
    "account_name": "value",
    "limit": 1,
    "marker": "value",
    "offset": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC ListVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    CMDB分配的云厂商账户ID。
    **取值范围：**
    不涉及。
  data.[N].vendor
    string    **参数解释：**
    云厂商信息。
    **取值范围：**
    - RMS： 华为云。
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - VMWARE：VMware。
    - OPENSTACK：openstack云平台。
    - HCS：Huawei Cloud Stack。
    - OTHER：其他云厂商。
  data.[N].account_id
    string    **参数解释：**
    供应商的账户ID。
    **取值范围：**
    字符串，长度0到64个字符。
  data.[N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    不涉及。
  data.[N].account_name
    string    **参数解释：**
    账户名。
    **取值范围：**
    字符串，长度0到64个字符。
  data.[N].ak
    string    **参数解释：**
    账户ak。
    **取值范围：**
    字符串，长度0到64个字符。
  data.[N].sync_status
    string    **参数解释：**
    任务状态。
    **取值范围：**
    - waiting：待启动。
    - running：同步中。
    - success：同步成功。
    - failed：同步失败。
  data.[N].failure_msg
    string    **参数解释：**
    错误信息。
    **取值范围：**
    不涉及。
  data.[N].sync_date
    string    **参数解释：**
    同步时间。
    **取值范围：**
    不涉及。
  data.[N].create_time
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  data.[N].update_time
    string    **参数解释：**
    更新时间。
    **取值范围：**
    不涉及。
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "account_id": "ssstest21321",
      "account_name": "ssssss",
      "ak": "sss",
      "create_time": "7/31/25, 5:07 PM",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "failure_msg": null,
      "id": "688b32521c083f512c338cf2",
      "sync_date": null,
      "sync_status": null,
      "update_time": "7/31/25, 5:07 PM",
      "vendor": "HCS"
    },
    {
      "account_id": "52.154.20.10",
      "account_name": "dhsdhsdhsd",
      "ak": "test_api_1",
      "create_time": "7/24/25, 3:46 PM",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "failure_msg": "network is disconnected or the user or password is incorrect.",
      "id": "6881e4d870bbfa13eb9fb988",
      "sync_date": "7/31/25, 4:44 PM",
      "sync_status": "failed",
      "update_time": "7/24/25, 3:46 PM",
      "vendor": "HCS"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
