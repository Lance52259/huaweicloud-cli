# ScaleStore

对指定的知识仓实例进行扩容或缩容。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/stores/scale`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cu_num
    required    integer    body    **参数解释：**
    扩容或缩容后cu规格的最终数量
    **约束限制：**
    "action"为"SCALE_OUT"时，cu_num值要大于当前已有cu规格的数量；cu_num不能超过CU配额，如有大量需求，请提工单申请。
    "action"为"SCALE_IN"时，cu_num值要小于当前已有cu规格的数量。
    **取值范围：**
    大于0
    **默认取值：**
    不涉及
  --store_name
    required    string    body    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action
    optional    string    body    **参数解释：**
    变更动作。
    **约束限制：**
    不涉及
    **取值范围：**
    SCALE_OUT：扩容
    SCALE_IN：缩容
    **默认取值：**
    SCALE_OUT
```

## 请求示例

```bash
hcloud DWR ScaleStore/v1 --cli-profile=profileName --cu_num=1 --store_name=value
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
    SCALING_IN：缩容中
    **默认取值:**
    不涉及。
  data.cu_num
    integer    **参数解释：**
    扩容后cu规格的数量
    **约束限制：**
    cu_num值要大于当前已有cu规格的数量
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "cu_num": 10,
    "id": "a3dbc6b6-4279-4472-8ff0-f031ed7cf96c",
    "job_id": "8aa4baba-84ea-4a23-b129-06bf7353778a",
    "status": "SCALING",
    "store_name": "test-storename"
  },
  "message": "Request success, store is scaling"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
