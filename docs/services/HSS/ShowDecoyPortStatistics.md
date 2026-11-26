# ShowDecoyPortStatistics

查询诱饵端口主机统计

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/honeypot-port/host-statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
hcloud HSS ShowDecoyPortStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_num
    integer    **参数解释**：
    开启防护的主机数量
    **取值范围**：
    最小值0，最大值2147483647
  policy_num
    integer    **参数解释**：
    策略数量
    **取值范围**：
    最小值0，最大值2147483647
  event_num
    integer    **参数解释**：
    未处理的事件数量
    **取值范围**：
    最小值0，最大值2147483647
  linux_propose.[N].port
    integer    **参数解释**：
    端口号
    **取值范围**：
    最小值0，最大值65535
  linux_propose.[N].protocol
    string    **参数解释**：
    协议类型
    **取值范围**：
    - tcp
    - tcp6
  windows_propose.[N].port
    integer    **参数解释**：
    端口号
    **取值范围**：
    最小值0，最大值65535
  windows_propose.[N].protocol
    string    **参数解释**：
    协议类型
    **取值范围**：
    - tcp
    - tcp6
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "event_num": 5,
  "host_num": 10,
  "linux_propose": [
    {
      "port": 22,
      "protocol": "tcp"
    }
  ],
  "policy_num": 3,
  "windows_propose": [
    {
      "port": 3389,
      "protocol": "tcp"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
