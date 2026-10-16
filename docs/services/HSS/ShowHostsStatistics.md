# ShowHostsStatistics

统计服务器数据。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/host-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud HSS ShowHostsStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    服务器总数
  risk_num
    integer    有风险服务器数
  unprotected_num
    integer    未防护服务器数
  not_installed_num
    integer    Agent未安装数
  installed_failed_num
    integer    Agent安装失败数
  not_online_num
    integer    Agent不在线数
  version_basic_num
    integer    开启基础版服务器数
  version_advanced_num
    integer    开启专业版服务器数
  version_enterprise_num
    integer    开启企业版服务器数
  version_premium_num
    integer    开启旗舰版服务器数
  version_wtp_num
    integer    开启网页防篡改版服务器数
  version_container_num
    integer    开启容器版服务器数
  host_group_num
    integer    服务器组总数
  server_group_num
    integer    资产服务器组数量
  asset_value_list.[N].value_type
    string    重要性类型
  asset_value_list.[N].host_num
    integer    主机数量
  server_group_list.[N].server_group_id
    string    服务器组ID
  server_group_list.[N].server_group_name
    string    服务器组名称
  server_group_list.[N].host_num
    integer    服务器组分配的主机数量
  ignore_host_num
    integer    已忽略服务器数
  protected_num
    integer    防护中服务器数
  protect_interrupt_num
    integer    防护中断服务器数
  idle_num
    integer    空闲配额数
  premium_non_sp_num
    integer    旗舰版主机未开启agent自保护数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_value_list": [
    {
      "host_num": 1,
      "value_type": "important"
    }
  ],
  "host_group_num": 1,
  "idle_num": 1,
  "ignore_host_num": 1,
  "installed_failed_num": 1,
  "not_installed_num": 1,
  "not_online_num": 1,
  "premium_non_sp_num": 1,
  "protect_interrupt_num": 1,
  "protected_num": 1,
  "risk_num": 2,
  "server_group_list": [
    {
      "host_num": 1,
      "server_group_id": "xxx",
      "server_group_name": "xxx"
    }
  ],
  "server_group_num": 1,
  "total_num": 1,
  "unprotected_num": 1,
  "version_advanced_num": 1,
  "version_basic_num": 1,
  "version_container_num": 1,
  "version_enterprise_num": 1,
  "version_premium_num": 1,
  "version_wtp_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
