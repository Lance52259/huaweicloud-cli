# ShowFlavorDetail

查询规格详细信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/flavors/{{flavor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_id
    required    string    path    参数解释：
    规格id。
    约束限制：
    不涉及
    取值范围：
    实例规格列表接口返回的id。
    默认取值：
    不涉及
```

## 请求示例

```bash
hcloud CSS ShowFlavorDetail/v1 --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  str_id
    string    **参数解释**：
    规格id。
    **取值范围**：
    不涉及
  name
    string    **参数解释**：
    规格名称。
    **取值范围**：
    不涉及
  condOperationStatus
    string    **参数解释**：
    此参数是Region级配置，某个AZ没有在condOperationAz参数中配置时默认使用此参数的取值。
    **取值范围**：
      - normal：正常商用。
      - sellout：售罄。
  condOperationAz
    string    **参数解释**：
    此参数是AZ级配置，某个AZ没有在此参数中配置时默认使用condOperationAz参数的取值。此参数的配置格式“az(xx)”。()内为某个AZ的flavor状态，()内必须要填有状态，不填为无效配置。状态的取值范围与condOperationStatus参数相同。
    **取值范围**：
    不涉及
  flavor_detail.[N].name
    string    **参数解释**：
    属性名称。
    **取值范围**：
      - cpu：规格CPU属性。
      - mem：规格内存属性。
      - diskrange：规格磁盘取值范围属性。
      - flavorTypeCn：中文规格分类属性。
      - flavorTypeEn：英文规格分类属性。
  flavor_detail.[N].value
    string    **参数解释**：
    属性值。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "condOperationAz": "cn-north-7a(sellout),cn-north-7b(normal),cn-north-7c(normal)",
  "condOperationStatus": "normal",
  "flavor_detail": [
    {
      "name": "cpu",
      "value": "2"
    },
    {
      "name": "diskrange",
      "value": "40,800"
    },
    {
      "name": "flavorTypeCn",
      "value": "通用计算型"
    },
    {
      "name": "flavorTypeEn",
      "value": "General computing"
    },
    {
      "name": "mem",
      "value": "8"
    }
  ],
  "name": "ess.spec-2u8g",
  "str_id": "b58dfcfb-5f73-4f05-8c06-5171b12fd618"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
