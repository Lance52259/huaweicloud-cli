# ShowResizeFlavors

查询指定集群可以变更到哪些规格

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/resize-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --clusterId
    required    string    query    **参数解释**：
    指定查询的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CSS ShowResizeFlavors/v1 --cli-profile=profileName --project_id=value --clusterId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    引擎类型id。
    **取值范围**：
    不涉及
  dbname
    string    **参数解释**：
    引擎名称。
    **取值范围**：
    不涉及
  versions.[N].id
    string    **参数解释**：
    引擎版本id。
    **取值范围**：
    不涉及
  versions.[N].name
    string    **参数解释**：
    引擎版本名称。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].str_id
    string    **参数解释**：
    规格id。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].cpu
    integer    **参数解释**：
    实例的CPU核数。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].ram
    integer    **参数解释**：
    实例的内存大小。单位GB。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].name
    string    **参数解释**：
    规格名称。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].region
    string    **参数解释**：
    节点规格支持的Region。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].diskrange
    string    **参数解释**：
    实例的硬盘容量范围，单位GB。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].typename
    string    **参数解释**：
    节点类型。
    **取值范围**：
    - ess：数据节点。
    - ess-cold：冷数据节点。
    - ess-client：Client节点。
    - ess-master：Master节点。
    - lgs：LogStash节点。
  versions.[N].flavors.[N].condOperationStatus
    string    **参数解释**：
    规格售卖状态。
    **取值范围**：
    - normal：正常商用。
    - sellout：售罄。
  versions.[N].flavors.[N].localdisk
    string    **参数解释**：
    是否本地盘。
    **取值范围**：
    - false：非本地盘规格。
    - true：本地盘规格。
  versions.[N].flavors.[N].edge
    boolean    **参数解释**：
    是否边缘区规格。
    **取值范围**：
    - false：中心可用区规格。
    - true：边缘可用区规格。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dbname": "elasticsearch",
  "id": "cf7e2c8f-096c-4fcf-b174-1ebe060679fb",
  "versions": [
    {
      "flavors": [
        {
          "condOperationStatus": "normal",
          "cpu": 2,
          "diskrange": "40,800",
          "edge": false,
          "localdisk": "false",
          "name": "ess.spec-2u8g",
          "ram": 8,
          "region": "cn-north-7",
          "str_id": "b58dfcfb-5f73-4f05-8c06-5171b12fd618=",
          "support": true,
          "typename": "ess"
        }
      ],
      "id": "01f53413-0a58-4b0c-848a-f625846bae23",
      "name": "7.10.2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
