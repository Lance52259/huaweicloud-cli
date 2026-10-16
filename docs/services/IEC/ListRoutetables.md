# ListRoutetables

查询路由列表

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/routetables`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    路由表ID
  --limit
    optional    integer    query    每页的最大数
  --name
    optional    string    query    路由表名称。
  --offset
    optional    integer    query    偏移量
  --vpc_id
    optional    string    query    vpc的ID
```

## 请求示例

1. 执行 `hcloud IEC ListRoutetables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListRoutetables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "vpc_id": "value"
  }
}
```

```bash
hcloud IEC ListRoutetables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routetables.[N].id
    string    路由表ID
    
    取值范围：标准UUID
  routetables.[N].name
    string    路由表名称
    
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  routetables.[N].vpc_id
    string    路由表所在的虚拟私有云ID
  routetables.[N].domain_id
    string    帐号ID
  routetables.[N].description
    string    路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  routetables.[N].default
    boolean    是否为默认路由表
    
    取值范围：true表示默认路由表；false表示自定义路由表
  count
    integer    数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "routetables": [
    {
      "default": false,
      "domain_id": "2b76febbe5d34eac85d26435c1f15809",
      "id": "b96df94c-7d3b-4e5f-8852-16646a27ef95",
      "name": "test1",
      "vpc_id": "af5b7439-5969-11eb-acfa-fa16408859a1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
