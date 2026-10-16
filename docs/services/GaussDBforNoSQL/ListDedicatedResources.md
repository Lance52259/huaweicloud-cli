# ListDedicatedResources

查询专属资源列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dedicated-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询专属资源个数上限值。
      - 取值范围：1~100。不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    索引位置偏移量。
      - 索引位置偏移量，表示从指定project ID下最新的专属资源创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的专属资源信息。
      - 取值大于或等于0。
      - 不传该参数时，查询偏移量默认为0，表示从最新的创建时间对应的专属资源开始查询。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListDedicatedResources --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  resources.[N].id
    string    专属资源ID。
  resources.[N].resource_name
    string    专属资源的名称。
  resources.[N].engine_name
    string    引擎名称。
  resources.[N].availability_zone
    string    可用区信息。
  resources.[N].architecture
    string    专属资源的计算架构。
  resources.[N].capacity.vcpus
    integer    CPU核数。
  resources.[N].capacity.ram
    integer    内存大小，单位GB。
  resources.[N].capacity.volume
    integer    存储大小，单位GB
  resources.[N].status
    string    专属资源的状态信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "architecture": "X86",
      "availability_zone": "az1,az2,az3",
      "capacity": {
        "ram": 1536,
        "vcpus": 192,
        "volume": 300000
      },
      "engine_name": "cassandra",
      "id": "300acc71-eca9-4c6b-9a4e-0d25e20fe54c",
      "resource_name": "nosql-dedicated-resource-1",
      "status": "NORMAL"
    },
    {
      "architecture": "X86",
      "availability_zone": "az1,az2,az3",
      "capacity": {
        "ram": 1536,
        "vcpus": 192,
        "volume": 300000
      },
      "engine_name": "cassandra",
      "id": "4c423cd8-551f-4b74-934f-8534e4a9bf2b",
      "resource_name": "nosql-dedicated-resource-2",
      "status": "BUILDING"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
