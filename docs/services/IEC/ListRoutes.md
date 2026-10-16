# ListRoutes

查询路由列表

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/routetables/{{routetable_id}}/routes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --routetable_id
    required    string    path    路由表ID
```

## 请求示例

```bash
hcloud IEC ListRoutes --cli-profile=profileName --routetable_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routes.[N].type
    string    路由的类型
    
    取值范围：
        1）ecs：弹性云服务器
        2）vip：虚拟IP
        3）local：系统路由，不可修改和删除
  routes.[N].destination
    string    路由的目的网段
    
    约束：合法的CIDR格式
  routes.[N].nexthop
    string    路由下一跳对象的ID
    
    取值范围：
        1）当type为ecs时，传入ecs实例ID；
        2）当type为vip时，取值为vip对应的IP地址；
  routes.[N].description
    string    路由的描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routes": [
    {
      "description": "",
      "destination": "172.16.0.0/26",
      "nexthop": "-",
      "type": "local"
    },
    {
      "description": "",
      "destination": "198.19.128.0/20",
      "nexthop": "-",
      "type": "local"
    },
    {
      "description": "",
      "destination": "127.0.0.0/8",
      "nexthop": "-",
      "type": "local"
    },
    {
      "description": "",
      "destination": "100.64.0.0/10",
      "nexthop": "-",
      "type": "local"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
