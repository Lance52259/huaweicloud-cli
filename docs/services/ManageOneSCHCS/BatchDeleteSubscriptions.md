# BatchDeleteSubscriptions

删除购物车中产品，支持单个删除、批量删除、清空功能。（当产品ID列表长度为1且值为“all”或者“ALL”时，表示清空购物车；当列表长度为1且值不为“all”也不为“ALL”时，表示删除一个产品；长度大于1，且值都不为all，ALL，表示删除多个产品）
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"ids:["20200321133319663519945"]}' https://accessip:port/rest/shoppingcart/v3.0/subscriptions/delete
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/shoppingcart/v3.0/subscriptions/delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --ids.[N]
    optional    array<string>    body    购物车中订单ID列表。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS BatchDeleteSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS BatchDeleteSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchDeleteSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
