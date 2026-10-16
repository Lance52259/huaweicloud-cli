# ShowRaspProtectStatistics

防护数据统计：统计已添加防护服务器的数量以及近七天微服务RASP攻击数量。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/statistics`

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
hcloud HSS ShowRaspProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protect_host_num
    integer    **参数解释**
    当前项目（或指定企业项目）下已添加应用防护的云服务器总数，统计范围为所有已启用RASP防护的主机
    **取值范围**
    取值0-为该项目下云服务器总数量（无上限，实际受账号资源配额限制）
  anti_tampering_num
    integer    **参数解释**
    近7天内当前项目（或指定企业项目）下RASP防护成功拦截的篡改类攻击总数，与功能介绍中'近七天微服务RASP攻击数量'对应
    **取值范围**
    取值0-无上限（实际受攻击频次限制）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "anti_tampering_num": 0,
  "protect_host_num": 9
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
