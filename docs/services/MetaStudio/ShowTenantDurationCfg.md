# ShowTenantDurationCfg

查询用户配置的个性化音频时长

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/tenant-duration-cfg`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud MetaStudio ShowTenantDurationCfg --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tenant_id
    string    租户id
  basic_min
    integer    基础版最低时长（秒）
  basic_max
    integer    基础版最高时长（秒）
  basic_advice_value
    integer    建议时长（秒）
  middle_min
    integer    进阶版最低时长（秒）
  middle_max
    integer    进阶版最高时长（秒）
  middle_advice_value
    integer    建议时长（秒）
  advance_min
    integer    高级版最低时长（秒）
  advance_max
    integer    高级版最高时长（秒）
  advance_advice_value
    integer    建议时长（秒）
  flexus_min
    integer    flexus版最低时长（秒）
  flexus_max
    integer    flexus版最高时长（秒）
  flexus_advice_value
    integer    flexus建议时长（秒）
  cmww_min
    integer    出门问问最低时长（秒）
  cmww_max
    integer    出门问问最高时长（秒）
  cmww_advice_value
    integer    出门问问建议时长（秒）
  ljzn_min
    integer    逻辑智能最低时长（秒）
  ljzn_max
    integer    逻辑智能最高时长（秒）
  ljzn_advice_value
    integer    逻辑智能建议时长（秒）
  short_assess_min
    integer    短任务质量检测最低时长（秒）
  short_assess_max
    integer    短任务质量检测最高时长（秒）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "advance_advice_value": 3600,
  "advance_max": 12000,
  "advance_min": 1800,
  "basic_advice_value": 300,
  "basic_max": 600,
  "basic_min": 120,
  "cmww_advice_value": 300,
  "cmww_max": 12000,
  "cmww_min": 30,
  "flexus_advice_value": 120,
  "flexus_max": 300,
  "flexus_min": 30,
  "ljzn_advice_value": 10,
  "ljzn_max": 15,
  "ljzn_min": 5,
  "middle_advice_value": 900,
  "middle_max": 1800,
  "middle_min": 600,
  "tenant_id": "05c9b8888380d5c32fb0c00cfa2aedb2"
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
