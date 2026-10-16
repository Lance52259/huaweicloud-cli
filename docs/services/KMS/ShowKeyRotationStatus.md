# ShowKeyRotationStatus

- 功能介绍：查询用户主密钥轮换状态。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/get-key-rotation-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS ShowKeyRotationStatus --cli-profile=profileName --project_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_rotation_enabled
    boolean    密钥轮换状态，默认为“false”，表示关闭密钥轮换功能。
  rotation_interval
    integer    轮换周期，取值范围为30~365的整数。
    周期范围设置根据密钥使用频率进行，若密钥使用频率高，建议设置为短周期；反之，则设置为长周期。
  last_rotation_time
    string    上一次密钥轮换时间。时间戳，即从1970年1月1日至该时间的总秒数。
  number_of_rotations
    integer    密钥轮换次数。
  key_materials.[N].material_id
    string    **参数解释：**
    密钥材料ID
    **取值范围：**
    uuid格式
  key_materials.[N].charge_id
    string    **参数解释：**
    计费ID
    **取值范围：**
    不涉及
  key_materials.[N].create_time
    string    **参数解释：**
    密钥材料创建时间
    **取值范围：**
    不涉及
  key_materials.[N].expiration_time
    string    **参数解释：**
    密钥材料过期时间
    **取值范围：**
    不涉及
  key_materials.[N].state
    integer    **参数解释：**
    密钥材料状态
    **取值范围：**
    0：等待轮转状态；2：启用状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_rotation_enabled": true,
  "last_rotation_time": "1501578672000",
  "number_of_rotations": 3,
  "rotation_interval": 30
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
