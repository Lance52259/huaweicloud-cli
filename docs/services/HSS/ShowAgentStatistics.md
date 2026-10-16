# ShowAgentStatistics

查询待升级agent数，在线/离线agent数量。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/agent/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --container_type
    optional    integer    query    是否为容器资产。
    0 - 否
    1 - 是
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
hcloud HSS ShowAgentStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  wait_upgrade_num
    integer    待升级数量
  online_num
    integer    在线数量
  not_online_num
    integer    不在线数量
  offline_num
    integer    离线数量
  incluster_num
    integer    集群内节点数
  not_incluster_num
    integer    非集群内节点数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incluster_num": 8,
  "not_incluster_num": 19,
  "not_online_num": 5,
  "offline_num": 21,
  "online_num": 44,
  "wait_upgrade_num": 28
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
