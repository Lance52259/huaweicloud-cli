# UpdateRoutetable

更新路由表基本信息

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/routetables/{{routetable_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --routetable_id
    required    string    path    路由表ID
  --routetable.description
    optional    string    body    路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  --routetable.name
    optional    string    body    路由表名称
    
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

```bash
hcloud IEC UpdateRoutetable --cli-profile=profileName --routetable_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routetable.id
    string    路由表ID
    
    取值范围：标准UUID
  routetable.name
    string    路由表名称
    
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  routetable.subnets.[N].id
    string    对象ID，uuid。
  routetable.vpc_id
    string    路由表所在的虚拟私有云ID
  routetable.domain_id
    string    帐号ID
  routetable.description
    string    路由表描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
  routetable.default
    boolean    是否为默认路由表
    
    取值范围：true表示默认路由表；false表示自定义路由表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routetable": {
    "default": false,
    "description": "this is a test",
    "domain_id": "2b76febbe5d34eac85d26435c1f15809",
    "id": "b96df94c-7d3b-4e5f-8852-16646a27ef95",
    "name": "test1",
    "vpc_id": "af5b7439-5969-11eb-acfa-fa16408859a1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
