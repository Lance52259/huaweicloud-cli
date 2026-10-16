# ListFlavors

该接口用于查询并显示支持的实例规格对应的ID。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/es-flavors`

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
hcloud CSS ListFlavors/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].version
    string    Esasticsearch引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  versions.[N].flavors.[N].cpu
    integer    实例的CPU核数。
  versions.[N].flavors.[N].ram
    integer    实例的内存大小。单位GB。
  versions.[N].flavors.[N].name
    string    规格名称。
  versions.[N].flavors.[N].region
    string    可用region。
  versions.[N].flavors.[N].diskrange
    string    实例的硬盘容量范围。
  versions.[N].flavors.[N].availableAZ
    string    可用区。
  versions.[N].flavors.[N].flavor_id
    string    规格对应的ID。
  versions.[N].type
    string    实例类型，包括为ess、ess-cold、ess-master和ess-client。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "flavors": [
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 4,
          "diskrange": "40,2560",
          "flavor_id": "2d8daf1b-873f-4c2e-a7b9-2f9cbcf2f213",
          "name": "ess.spec-4u32g",
          "ram": 32,
          "region": "xx-xxx-xx"
        },
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 8,
          "diskrange": "80,5120",
          "flavor_id": "b3d33ec6-d58a-40f0-aa51-4f671ce64b2a",
          "name": "ess.spec-8u64g",
          "ram": 64,
          "region": "xx-xxx-xx"
        },
        {
          "availableAZ": "xx-xxx-xx,xx-xxx-xx",
          "cpu": 16,
          "diskrange": "160,10240",
          "flavor_id": "f74419ca-bc91-4558-b4e2-90eeefb37c6e",
          "name": "ess.spec-16u128g",
          "ram": 128,
          "region": "xx-xxx-xx"
        }
      ],
      "type": "ess",
      "version": "x.x.x"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
