# DeleteProduct

只有运营管理员和VDC管理员可以删除自己创建的产品，删除后查询不可见。
1. 处于草稿或者未发布状态的产品才能删除，同时处于草稿状态的产品只能由创建人删除；
2. 产品的字段is_default=true(即默认产品),只能由机机账户权限删除；
3. 产品有未完成的订单或有申请的资源实例时,不能删除该产品；
4. 华为云云联邦、云联邦HCS以及其他服务，删除产品时会同时删除endpoint信息；
5. 删除产品时，会同时删除对应的门户产品以及设置的审批时输入参数信息；如果是运营管理员删除产品，还会删除下线表记录；


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/product/v3.0/products/{{product_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --product_id
    required    string    path    产品ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteProduct --cli-profile=profileName --product_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
