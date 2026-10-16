# ApplyOpenapiStack

北向调用场景申请实例。不支持申请操作中包含用户输入组件的服务。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vapp/v3.0/instances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --count
    optional    integer    body    申请的实例数量，默认为1，最大支持10。
  --description
    optional    string    body    描述，最大长度1024。
  --enterprise_project_id
    optional    string    body    企业项目ID，最大长度256，不传时默认为default。
  --name
    optional    string    body    实例名称。只能由中文、英文字母、数字、中划线、下划线、小数点组成，且以中文或英文字母开头。长度不能超过248个字符。
  --params
    optional    string    body    实例参数信息，JSON结构，最大长度3M。
  --project_id
    optional    string    body    资源空间ID，最大长度36。
  --region_id
    optional    string    body    区域ID，最大长度64。
  --service_type
    optional    string    body    服务类型，最大长度36。
  --start_index
    optional    string    body    起始索引。申请的实例数量为1时不需要传该参数。申请的实例数量大于1时该参数必传，格式为4位数字，范围是0000-9999。示例：0001。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "count": 1,
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "params": "value",
    "project_id": "value",
    "region_id": "value",
    "service_type": "value",
    "start_index": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
