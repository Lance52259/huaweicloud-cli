# ListDevServerFlavors

查询规格列表接口用于获取系统中所有可用的资源规格信息。该接口适用于以下场景：当用户需要了解可用的资源规格，以便在创建或调整Lite Server实例时选择合适的配置时，可以通过此接口获取规格列表。使用该接口的前提条件是用户已登录并具有查询规格的权限。查询操作完成后，接口将返回所有可用的资源规格信息，包括规格ID、CPU、内存、存储等详细配置。若用户无权限操作或系统中没有可用的资源规格，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --arch
    optional    string    query    **参数解释**：规格的CPU架构。
    **约束限制**：不涉及。
    **取值范围**：
    - X86：CPU架构为X86
    - ARM：CPU架构为ARM
    **默认取值**：不涉及。
  --charging_mode
    optional    string    query    **参数解释**：计费模式。
    **约束限制**：不涉及。
    **取值范围**：
    - PRE_PAID：计费模式为包年/包月
    - POST_PAID：计费模式为按需计费
    **默认取值**：不涉及。
  --server_type
    optional    string    query    **参数解释**：服务类型。
    **约束限制**：不涉及。
    **取值范围**：
    - BMS：资源类型为裸金属服务器
    - ECS：资源类型为弹性云服务器
    - HPS：资源类型为超节点服务器
    
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListDevServerFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].arch
    string    **参数解释**：CPU架构。
    **约束限制**：不涉及。
    **取值范围**：
    - X86：CPU架构为X86
    - ARM：CPU架构为ARM
    
    **默认取值**：不涉及。
  data.[N].availability_zone
    string    **参数解释**：分区名。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  data.[N].charging_mode
    string    **参数解释**：计费模式。
    **约束限制**：不涉及。
    **取值范围**：
    - PRE_PAID：计费模式为包年/包月
    - POST_PAID：计费模式为按需计费
    **默认取值**：不涉及。
  data.[N].count
    integer    **参数解释**：数量。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].flavor
    string    **参数解释**：规格名称。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].flavor_type
    string    **参数解释**：规格类型。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].roce_num
    integer    **参数解释**：roce数量。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].server_type
    string    **参数解释**：服务类型。
    **约束限制**：不涉及。
    **取值范围**：
    - BMS：资源类型为裸金属服务器
    - ECS：资源类型为弹性云服务器
    - HPS：资源类型为超节点服务器
    
    **默认取值**：不涉及。
  data.[N].sku_code
    string    **参数解释**：计费码。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].specification
    string    **参数解释**：规格详情。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].status
    string    **参数解释**：状态。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  data.[N].is_sold_out
    boolean    **参数解释**：是否售罄。
    **约束限制**：不涉及。
    **取值范围**：
    - true：已售罄
    - false：未售罄
    
    **默认取值**：false。
  pages
    integer    **参数解释**：总的页数。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  size
    integer    **参数解释**：每一页的数量。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
  total
    integer    **参数解释**：总的记录数量。
    **约束限制**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "arch": "ARM",
      "availability_zone": "cn-southwest-283a",
      "charging_mode": "PRE_PAID",
      "count": 1,
      "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
      "flavor_type": "ASCEND_SNT9C",
      "is_sold_out": false,
      "roce_num": 0,
      "server_type": "HPS",
      "sku_code": "modelarts.vm.cpu.free",
      "specification": "kat3ne-8.48xlarge.8.800t.matrix | 192cores | 2048GB | NPU: 8 * SNT9C/8*64GiB",
      "status": "ACTIVE"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
