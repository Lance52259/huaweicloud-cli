# ListInstances

获取智能购买组创建的实例信息

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`GET /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}/instances`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --auto_launch_group_id
    required    string    path    智能购买组ID
  --domain_id
    required    string    path    租户域ID
  --limit
    optional    integer    query    查询返回实例数量限制
    取值范围：1-1000。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的唯一标识
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CMS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS ListInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "auto_launch_group_id": "value",
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CMS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].name
    string    实例名称。
  instances.[N].id
    string    实例ID。
  instances.[N].availability_zone_id
    string    可用区ID
  instances.[N].flavor_id
    string    实例规格
  instances.[N].status
    string    实例状态
  instances.[N].sell_mode
    string    销售模型，枚举值
    spot：竞价实例
    onDemand：按需实例
  page_info.next_marker
    string    返回下一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "availability_zone_id": "az1",
      "flavor_id": "s3.large.2",
      "id": "5bbcc3c4-1da2-4437-a48a-66f15b1b13f9",
      "name": "server1",
      "sell_mode": "onDemand",
      "status": "ACTIVE"
    }
  ],
  "page_info": {
    "next_marker": "616fb98f-46ca-475e-917e-2563e5a8cd19"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
