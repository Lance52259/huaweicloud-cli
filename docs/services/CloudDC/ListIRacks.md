# ListIRacks

用户下单后，用户上报iRack设备列表。该 API 可以查看 iRack 实例与关联imetal数量列表。

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/iracks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    query    区域
  --limit
    optional    string    query    分页大小，取值范围为[1,2000]，默认2000
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id
  --order
    optional    string    query    排序升、降序
```

## 请求示例

1. 执行 `hcloud CloudDC ListIRacks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListIRacks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "marker": "value",
    "order": "value",
    "region": "value"
  }
}
```

```bash
hcloud CloudDC ListIRacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  iracks.[N].id
    string    机柜ID，资源的唯一标识
  iracks.[N].name
    string    机柜名称
  iracks.[N].dc
    string    机房名称
  iracks.[N].region
    string    局点信息
  iracks.[N].location
    string    机柜位置
  iracks.[N].size
    string    机柜尺寸
  iracks.[N].unit
    string    机柜U位
  iracks.[N].power
    string    机柜额定功率
  iracks.[N].description
    string    描述
  iracks.[N].tags.[N].key
    string    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范。
  iracks.[N].tags.[N].value
    string    值,每个值最大长度255个字符。
  iracks.[N].order_status
    string    订单状态
  iracks.[N].is_cloud_based
    string    是否云化纳管柜
  iracks.[N].operation_status
    integer    操作状态
  iracks.[N].freeze_effect
    integer    冻结效果
  iracks.[N].scene
    string    冻结场景
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
  page_info.current_count
    integer    本页返回条目数量
  count
    integer    机柜总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "iracks": [
    {
      "dc": "",
      "description": "",
      "freeze_effect": 0,
      "id": "",
      "is_cloud_based": "true",
      "location": "",
      "name": "",
      "operation_status": 0,
      "order_status": "",
      "power": "",
      "region": "cn-southwest-242",
      "scene": "string",
      "size": "",
      "tags": "",
      "unit": ""
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "01939592-e8fe-7d9b-9332-d58948637755",
    "previous_marker": "01939592-e8fe-7d9b-9332-4589486377a4"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
