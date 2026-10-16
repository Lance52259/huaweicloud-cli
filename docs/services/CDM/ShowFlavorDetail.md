# ShowFlavorDetail

查询指定规格ID的规格详请。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/flavors/{{flavor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_id
    required    string    path    规格ID，获取方法请参见[查询版本规格](ShowFlavors.xml)。
```

## 请求示例

```bash
hcloud CDM ShowFlavorDetail --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    规格名称
  str_id
    string    规格ID
  flavor_detail.[N].name
    string    规格属性名称，如mem、cpu。
  flavor_detail.[N].value
    string    规格属性值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor_detail": [
    {
      "name": "cpu",
      "value": 8
    },
    {
      "name": "mem",
      "value": 16
    },
    {
      "name": "volumeType",
      "value": "SATA"
    },
    {
      "name": "flavor",
      "value": "s6.2xlarge.2"
    }
  ],
  "name": "cdm.large",
  "str_id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
