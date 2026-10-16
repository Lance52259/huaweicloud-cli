# UpdateOtherResource

资源纳管，修改资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/other-resources/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    **参数解释：**
    资源id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --agent_id
    optional    string    body    **参数解释：**
    uniagent的id(UniAgent唯一标识)值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --ecs_id
    optional    string    body    **参数解释：**
    uniagent的id(UniAgent唯一标识)值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --instance_id_list.[N]
    optional    array<string>    body    **参数解释：**
    实例id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度36个字符。
    **默认取值：**
    不涉及。
  --manufacturer
    optional    string    body    **参数解释：**
    服务器厂商。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    body    **参数解释：**
    资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --os_type
    optional    string    body    **参数解释：**
    操作系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    - windows：windows操作系统类型。
    - linux：linux操作系统类型。
    **默认取值：**
    不涉及。
  --pm_model
    optional    string    body    **参数解释：**
    服务器型号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --port
    optional    integer    body    **参数解释：**
    端口号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --private_ip
    optional    string    body    **参数解释：**
    私有ip。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --region_id
    optional    string    body    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    关联的区域region的id。
    **默认取值：**
    不涉及。
  --serial_number
    optional    string    body    **参数解释：**
    服务器唯一序列号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --version
    optional    string    body    **参数解释：**
    版本。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC UpdateOtherResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateOtherResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_id": "value",
    "description": "value",
    "ecs_id": "value",
    "instance_id_list": [
      {}
    ],
    "manufacturer": "value",
    "name": "value",
    "os_type": "value",
    "pm_model": "value",
    "port": 1,
    "private_ip": "value",
    "region_id": "value",
    "serial_number": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "67f4d6b55b7cc35024969ae8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
