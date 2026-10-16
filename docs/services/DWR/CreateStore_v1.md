# CreateStore

创建知识仓实例。知识仓实例名称region内唯一。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/stores/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --availability_zones.[N]
    required    array<string>    body    **参数解释：**
    可用区ID列表，支持1个，或者多个。
    **约束限制：**
    不涉及。
  --flavor.cu
    required    string    body    **参数解释：**
    CU规格。
    **约束限制：**
    不涉及。
    **取值范围：**
    xlarge, 2xlarge, 4xlarge, 8xlarge, 16xlarge。
    **默认取值:**
    不涉及。
  --flavor.num
    required    integer    body    **参数解释：**
    选择CU规格的数量。
    **约束限制：**
    不能超过CU配额，如有大量需求，请提工单申请。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --region
    required    string    body    **参数解释：**
    区域ID。
    **约束限制**：
    不涉及。
    **取值范围：**
    取值：非空，请参见地区和终端节点。
    **默认取值:**
    无
  --store_name
    required    string    body    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --charge_info.charge_mode
    optional    string    body    **参数解释：**
    计费模式。
    **约束限制：**
    当前只支持按需付费。
    **取值范围：**
    prePaid：预付费，即包年/包月。
    postPaid：后付费，即按需付费。
    **默认取值:**
    按需付费。
  --charge_info.is_auto_pay
    optional    boolean    body    **参数解释：**
    表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **约束限制：**
    在创建包周期时可指定。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --charge_info.is_auto_renew
    optional    boolean    body    **参数解释：**
    表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **约束限制：**
    在创建包周期实例时可指定。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --charge_info.period_num
    optional    integer    body    **参数解释：**
    订购的时间。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    **取值范围：**
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3和5。
    **默认取值:**
    不涉及。
  --charge_info.period_type
    optional    string    body    **参数解释：**
    订购周期类型。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围：**
    month：包月。
    year：包年。
    **默认取值:**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    知识仓实例描述信息。
    **约束限制：**
    有效长度0-255字节。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWR CreateStore/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR CreateStore/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zones": [
      {}
    ],
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "description": "value",
    "flavor": {
      "cu": "value",
      "num": 1
    },
    "region": "value",
    "store_name": "value"
  }
}
```

```bash
hcloud DWR CreateStore/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释：**
    返回码。参见错误码章节。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  message
    string    **参数解释：**
    描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.id
    string    **参数解释：**
    知识仓实例id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.job_id
    string    **参数解释：**
    创建知识仓实例的任务id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.store_name
    string    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  data.status
    string    **参数解释：**
    知识仓实例状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    CREATING：创建中
    NORMAL：正常
    CREATED_FAILED：创建失败
    ABNORMAL：异常
    FROZEN：冻结
    DISK_FULL：存储空间已满
    DELETING：删除中
    DELETE_FAILED：删除失败
    SCALING：扩容中
    **默认取值:**
    不涉及。
  data.region
    string    **参数解释：**
    区域ID。
    **约束限制**：
    不涉及。
    **取值范围：**
    取值：非空，请参见地区和终端节点。
    **默认取值:**
    不涉及。
  data.availability_zones.[N]
    array<string>    **参数解释：**
    可用区ID列表，支持1个，或者多个。
    **约束限制：**
    不涉及。
  data.flavor.cu
    string    **参数解释：**
    CU规格。
    **约束限制：**
    不涉及。
    **取值范围：**
    xlarge, 2xlarge, 4xlarge, 8xlarge, 16xlarge。
    **默认取值:**
    不涉及。
  data.flavor.num
    integer    **参数解释：**
    选择CU规格的数量。
    **约束限制：**
    不能超过CU配额，如有大量需求，请提工单申请。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.charge_info.charge_mode
    string    **参数解释：**
    计费模式。
    **约束限制：**
    当前只支持按需付费。
    **取值范围：**
    prePaid：预付费，即包年/包月。
    postPaid：后付费，即按需付费。
    **默认取值:**
    按需付费。
  data.charge_info.period_type
    string    **参数解释：**
    订购周期类型。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围：**
    month：包月。
    year：包年。
    **默认取值:**
    不涉及。
  data.charge_info.period_num
    integer    **参数解释：**
    订购的时间。
    **约束限制：**
    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    **取值范围：**
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3和5。
    **默认取值:**
    不涉及。
  data.charge_info.is_auto_renew
    boolean    **参数解释：**
    表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **约束限制：**
    在创建包周期实例时可指定。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.charge_info.is_auto_pay
    boolean    **参数解释：**
    表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **约束限制：**
    在创建包周期时可指定。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.description
    string    **参数解释：**
    知识仓实例描述信息。
    **约束限制**：
    有效长度0-255
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "availability_zones": [
      "cn-north-7c"
    ],
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "description": null,
    "flavor": {
      "cu": "xlarge",
      "num": 1
    },
    "id": "a3dbc6b6-4279-4472-8ff0-f031ed7cf96c",
    "job_id": "8234ba08-74ca-4a23-b129-460f73537dfe",
    "region": "cn-north-7",
    "status": "CREATING",
    "store_name": "test-storename"
  },
  "message": "Request success, store is creating"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.10001005",
  "message": "Store already exists"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
