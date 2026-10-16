# CountOtherResource

查询IDC离线资源的数量。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/other-resources/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_state
    optional    string    query    **参数解释：**
    agent状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ONLINE：运行中。
    - OFFLINE：异常。
    - INSTALLING：安装中。
    - FAILED：安装失败。
    - UNINSTALLED：已卸载。
    - null：未安装。
    **默认取值：**
    不涉及。
  --create_since
    optional    string    query    **参数解释：**
    创建时间中的开始日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --create_until
    optional    string    query    **参数解释：**
    创建时间中的结束日期，参考ISO8601标准格式。
    **约束限制：**
    开始日期和结束日期，至少有一个日期存在。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ip
    optional    string    query    **参数解释：**
    私有ip。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_delegate_domain
    optional    boolean    query    **参数解释：**
    是否为sre。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：是sre。
    - false：非sre。
    **默认取值：**
    不涉及。
  --is_delegated
    optional    boolean    query    **参数解释：**
    是否已托管。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已经托管。
    - false：未托管。
    **默认取值：**
    不涉及。
  --name_list
    optional    array<string>    query    **参数解释：**
    资源名称，支持模糊查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --os_type
    optional    string    query    **参数解释：**
    操作系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    - windows：windows操作系统类型。
    - linux：linux操作系统类型。
    **默认取值：**
    不涉及。
  --os_version_list
    optional    string    query    **参数解释：**
    OS版本。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --region_id
    optional    string    query    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    关联的区域region的id。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    资源类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - vm：虚拟机。
    - PM：物理机。
    - Middleware：中间件设备。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC CountOtherResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CountOtherResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_state": "value",
    "create_since": "value",
    "create_until": "value",
    "ip": "value",
    "is_delegate_domain": true,
    "is_delegated": true,
    "name_list": [
      "value1"
    ],
    "os_type": "value",
    "os_version_list": "value",
    "region_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC CountOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    IDC线下资源总数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": 99
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
