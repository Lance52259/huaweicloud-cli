# ListFlavors

查询租户可选用的ESW实例规格

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/l2cg/flavors`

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
hcloud ESW ListFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].name
    string    - 参数解释：ESW实例规格名称。
    - 约束限制：不涉及。
    - 取值范围：
     - l2cg.small.ha
     - l2cg.medium.ha
     - l2cg.large.ha
    - 默认取值：不涉及。
  flavors.[N].id
    string    - 参数解释：ESW实例规格的唯一标识。
    - 约束限制：不涉及。
    - 取值范围：1-3。
    - 默认取值：不涉及。
  flavors.[N].connections
    integer    - 参数解释：该规格ESW实例可承载的二层连接数量。
    - 约束限制：不涉及。
    - 取值范围：1、3、6。
    - 默认取值：不涉及。
  flavors.[N].bandwidth
    integer    - 参数解释：该规格ESW实例可承载的最大带宽。
    - 约束限制：单位:Gbit/s。
    - 取值范围：3、5、10。
    - 默认取值：不涉及。
  flavors.[N].pps
    integer    - 参数解释：该规格ESW实例可承载的最大发包数。
    - 约束限制：不涉及。
    - 取值范围：500000、1000000、2000000。
    - 默认取值：不涉及。
  flavors.[N].available_zones.[N]
    array<string>    可用区id
  request_id
    string    - 参数解释：请求的唯一标识。
    - 约束限制：UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 3,
      "connections": 1,
      "id": "1",
      "name": "l2cg.small.ha",
      "pps": 500000
    },
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 5,
      "connections": 3,
      "id": "2",
      "name": "l2cg.medium.ha",
      "pps": 1000000
    },
    {
      "available_zones": [
        "cn-southwest-242b",
        "cn-southwest-242a"
      ],
      "bandwidth": 10,
      "connections": 6,
      "id": "3",
      "name": "l2cg.large.ha",
      "pps": 2000000
    }
  ],
  "request_id": "7c7d90893b78412b49b2075a685fdebd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
