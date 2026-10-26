# ListRoutetables

查询路由列表

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/routetables`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IEC ListRoutetables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListRoutetables --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC ListRoutetables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
