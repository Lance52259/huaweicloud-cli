# ShowResourceQuotas

查询配额信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/billing/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    optional    string    query    **参数解释**：
    收费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle ：包年/包月。
    - on_demand ：按需。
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
  --version
    optional    string    query    **参数解释**：
    主机开通的版本
    **约束限制**:
    不涉及
    **取值范围**：
    包含如下7种输入。
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowResourceQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].version
    string    **参数解释**：
    主机开通的版本
    **取值范围**：
    包含如下7种输入。
      - hss.version.null ：无。
      - hss.version.basic ：基础版。
      - hss.version.advanced ：专业版。
      - hss.version.enterprise ：企业版。
      - hss.version.premium ：旗舰版。
      - hss.version.wtp ：网页防篡改版。
      - hss.version.container.enterprise：容器版。
  data_list.[N].total_num
    integer    **参数解释**：
    总配额数
    **取值范围**：
    0-2000000
  data_list.[N].used_num
    integer    **参数解释**：
    已使用配额数
    **取值范围**：
    0-2000000
  data_list.[N].available_num
    integer    **参数解释**：
    可用总配额数
    **取值范围**：
    0-2000000
  data_list.[N].available_resources_list.[N].resource_id
    string    **参数解释**：
    资源ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].available_resources_list.[N].current_time
    string    **参数解释**：
    当前时间
    **取值范围**：
    字符长度1-64位
  data_list.[N].available_resources_list.[N].shared_quota
    string    **参数解释**：
    是否共享配额
    **取值范围**：
      - shared：共享的
      - unshared：非共享的
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "available_num": 1,
      "available_resources_list": [
        {
          "current_time": "2022-09-17T17:00:24Z",
          "resource_id": "9ecb83a7-8b03-4e37-a26d-c3e90ca97eea",
          "shared_quota": "shared"
        }
      ],
      "total_num": 2,
      "used_num": 1,
      "version": "hss.version.basic"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
