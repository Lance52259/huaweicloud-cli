# CreateRoutes

创建路由

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/routetables/{{routetable_id}}/add-routes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --routetable_id
    required    string    path    路由表ID
  --routes.[N].destination
    required    string    body    路由的目的网段
    
    约束：合法的CIDR格式, 目的地址不可更新
  --routes.[N].nexthop
    required    string    body    路由下一跳对象的ID
    
    取值范围：
        1）当type为ecs时，传入ecs实例ID；
        2）当type为vip时，取值为vip的ip地址；
  --routes.[N].type
    required    string    body    路由的类型
    
    取值范围：
        1）ecs：弹性云服务器
        2）vip：虚拟IP
  --routes.[N].description
    optional    string    body    路由的描述信息
    
    取值范围：0-255个字符，不能包含“<”和“>”
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC CreateRoutes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreateRoutes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "routes": [
      {
        "description": "string",
        "destination": " 0.0.0.0/0",
        "nexthop": "string",
        "type": "ecs"
      }
    ]
  },
  "path": {
    "routetable_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC CreateRoutes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
      "description": "abc",
      "destination": "10.10.10.0/24",
      "nexthop": "562203c6-e475-46de-81cb-ce8579459b18",
      "type": "ecs"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
