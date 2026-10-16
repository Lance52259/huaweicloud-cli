# ListGaussMySqlDedicatedResources

获取专属资源池列表，包括用户开通的所有专属资源池信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dedicated-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDB ListGaussMySqlDedicatedResources --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].id
    string    专属资源池ID。
  resources.[N].resource_name
    string    专属资源池名称
  resources.[N].engine_name
    string    数据库引擎名称
  resources.[N].architecture
    string    CPU架构
  resources.[N].status
    string    专属资源池状态
  resources.[N].capacity.ram
    integer    内存大小，单位GB
  resources.[N].capacity.volume
    integer    磁盘容量，单位GB
  resources.[N].capacity.vcpus
    integer    cpu核数
  resources.[N].availability_zone.[N]
    array<string>    专属资源池可用区信息。
  total_count
    integer    专属资源池数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "architecture": "ARM",
      "availability_zone": [
        "az1xahz"
      ],
      "capacity": {
        "ram": 256,
        "vcpus": 64,
        "volume": 10000000
      },
      "engine_name": "gaussdb-mysql",
      "id": "1d07f7ba-f140-46a7-b002-58ba22ee6ff3",
      "resource_name": "testdcc",
      "status": "NORMAL"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
