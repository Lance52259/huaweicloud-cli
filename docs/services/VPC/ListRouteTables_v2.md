# ListRouteTables

查询提交请求的账户的所有路由表列表，并根据过滤条件进行过滤

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/routetables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    路由表ID，可过滤对应ID的路由表
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页
  --subnet_id
    optional    string    query    子网ID，可过滤对应子网关联的路由表
  --vpc_id
    optional    string    query    虚拟私有云ID，可过滤对应虚拟私有云包含的路由表
```

## 请求示例

1. 执行 `hcloud VPC ListRouteTables/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListRouteTables/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC ListRouteTables/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routetables.[N].id
    string    功能说明：路由表ID
    
    取值范围：标准UUID
  routetables.[N].name
    string    功能说明：路由表名称
    
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  routetables.[N].default
    boolean    功能说明：是否为默认路由表
    
    取值范围：true表示默认路由表；false表示自定义路由表
  routetables.[N].subnets.[N].id
    string    路由表关联的子网ID
  routetables.[N].tenant_id
    string    项目ID
  routetables.[N].vpc_id
    string    路由表所在的虚拟私有云ID
  routetables.[N].description
    string    功能说明：路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  routetables.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  routetables.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routetables": [
    {
      "default": false,
      "description": "abc",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
      "name": "routetable-1234",
      "subnets": [
        {
          "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
        }
      ],
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
    },
    {
      "default": false,
      "description": "abc",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecfff89",
      "name": "routetable-5678",
      "subnets": [
        {
          "id": "8d4ce32f-d68a-4c4c-9f18-c68d8a5c7f2f"
        }
      ],
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f667809"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
