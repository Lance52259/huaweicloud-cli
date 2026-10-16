# ShowWtpProtectStatistics

防护数据统计：统计防护服务器数、防护目录数、近七天的已防御篡改攻击数。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/wtp/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
```

## 请求示例

```bash
hcloud HSS ShowWtpProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protect_host_num
    integer    **参数解释**:
    防护服务器总数，包含防护状态是防护中、部分防护、防护暂停、防护失败、防护中断和开启中共6种状态的服务器总数
    **取值范围**:
    最小值0，最大值1000000
  protect_success_host_num
    integer    **参数解释**:
    防护状态为防护中的服务器总数
    **取值范围**:
    最小值0，最大值1000000
  protect_fail_host_num
    integer    **参数解释**:
    防护状态为防护失败的服务器总数
    **取值范围**:
    最小值0，最大值1000000
  anti_tampering_num
    integer    **参数解释**:
    近168小时防护事件数
    **取值范围**:
    最小值0，最大值50000000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "anti_tampering_num": 313,
  "protect_fail_host_num": 1,
  "protect_host_num": 6,
  "protect_success_host_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
