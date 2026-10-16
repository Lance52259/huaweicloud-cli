# ListSparseBackupPolicy

查询稀疏备份策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/sparse-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud RDS ListSparseBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies
    array    备份策略集
  policies.id
    string    参数解释：
    
    备份策略ID。
    
    取值范围：
    
    不涉及。
  policies.keep_days
    integer    参数解释：
    
    备份文件可以保存的天数。
    
    取值范围：
    
    1~3660。
  policies.period
    string    参数解释：
    
    备份周期配置。
    
    取值范围：
    
    格式为“日期 月份 星期”形式的Cron表达式，时区为UTC时区。
    日期支持范围为1~31、特殊字符*（表示任意值）、特殊字符L（表示最后一天）。填写1~31或L时支持填写多个，以逗号隔开。
    月份支持范围为1~12、特殊字符*（表示任意值）。
    星期支持范围为1~7（1表示星期一，2表示星期二，依次类推）、特殊字符*（表示任意值）。填写1~7数字时支持填写多个，以逗号隔开。
  policies.start_time
    string    参数解释：
    
    全量备份时间段。自动备份将在该时间段内触发。
    
    取值范围：
    
    格式为hh:mm-HH:MM，为UTC时间。
    HH的值比hh大1。
    mm和MM的值相同，且取值必须为00。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "id": "58224169-73f0-466f-99e9-5760ed7ace7e",
      "keep_days": 7,
      "period": "* * 1,2,3,4,5,6,7",
      "start_time": "08:15-09:15"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
