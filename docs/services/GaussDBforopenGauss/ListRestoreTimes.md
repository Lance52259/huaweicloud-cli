# ListRestoreTimes

查询可恢复时间段。
如果您备份策略中的保存天数设置较长，建议您传入查询日期“date”。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/restore-time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --date
    required    string    query    所需查询的日期，为yyyy-mm-dd字符串格式，时区为UTC。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListRestoreTimes --cli-profile=profileName --project_id=value --instance_id=value --date=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  restore_time.[N].start_time
    integer    可恢复时间段的起始时间点，UNIX时间戳格式，单位是毫秒，时区是UTC。
  restore_time.[N].end_time
    integer    可恢复时间段的结束时间点，UNIX时间戳格式，单位是毫秒，时区是UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restore_time": [
    {
      "end_time": 1532742139000,
      "start_time": 1532001446987
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
