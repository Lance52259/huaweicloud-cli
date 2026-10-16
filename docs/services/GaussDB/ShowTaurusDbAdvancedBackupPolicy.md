# ShowTaurusDbAdvancedBackupPolicy

查询实例自动备份策略，包括基础备份策略和稀疏备份策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/advanced-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowTaurusDbAdvancedBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  begin_time
    string    **参数解释**：
    
    备份时间段开始时间。
    
    **取值范围**：
    
    非空，格式必须为hh:mm且有效，当前时间指UTC时间。
  end_time
    string    **参数解释**：
    
    备份时间段结束时间。
    
    **取值范围**：
    
    非空，格式必须为hh:mm且有效，当前时间指UTC时间。end_time必须大于begin_time。
  retention_num_backup_level1
    integer    **参数解释**：
    
    一级备份保留数量。当一级备份开关开启时，返回此参数。
    
    **取值范围**：
    
    不涉及。
  policies.[N].retention_days
    integer    **参数解释**：
    
    指定已生成的备份文件可以保存的天数。
    
    **取值范围**：
    
    1-732。
    您也可以联系客服申请开通最大保留天数为3660。
  policies.[N].period
    string    **参数解释**：
    
    备份周期配置。
    
    **取值范围**：
    
    格式必须为“日期 月份 星期”形式的Cron表达式，时区为UTC时区。
    日期支持填写1~31、特殊字符*（表示任意值）、特殊字符L（表示最后一天）。填写1~31或L时支持填写多个，需以逗号隔开。
    月份支持填写1~12、特殊字符*（表示任意值）。
    星期支持填写1~7，需以逗号隔开。
  policies.[N].policy_type
    string    **参数解释**:
    
    自动备份策略类型。
    
    **取值范围**：
      - base：表示基础策略。
      - sparse：表示稀疏策略。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "19:00",
  "end_time": "20:00",
  "policies": [
    {
      "period": "* * 1,2,3,4,5",
      "policy_type": "base",
      "retention_days": 7
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
