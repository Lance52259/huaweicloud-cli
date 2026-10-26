# ListHostGroup

查询主机组列表

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/lts/host-group-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter.host_group_name_list.[N]
    optional    array<string>    body    主机组名称列表。
  --filter.host_group_tag.tag_list.[N].key
    optional    string    body    标签Key
  --filter.host_group_tag.tag_list.[N].value
    optional    string    body    标签Value
  --filter.host_group_tag.tag_type
    optional    string    body    标签类型。AND：标签过滤的逻辑为与，OR：标签过滤的逻辑为或
  --filter.host_group_type
    optional    string    body    主机组类型。windows：windows类型，linux：linux类型
  --filter.host_name_list.[N]
    optional    array<string>    body    主机名称列表。
  --host_group_id_list.[N]
    optional    array<string>    body    主机组ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListHostGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListHostGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": {
      "host_group_name_list": [
        {}
      ],
      "host_group_tag": {
        "tag_list": [
          {
            "key": "value",
            "value": "value"
          }
        ],
        "tag_type": "value"
      },
      "host_group_type": "value",
      "host_name_list": [
        {}
      ]
    },
    "host_group_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListHostGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"result\":[{\"host_group_id\":\"598c77aa-c69b-42f0-8cb8-xxxx5b38\",\"host_group_name\":\"devspoxxxou1\",\"host_group_type\":\"lxxux\",\"host_id_list\":[\"dc1dab7e-b04xxxx\",\"xxxxx\"],\"host_group_tag\":[{\"key\":\"xxx\",\"value\":\"xxx\"},{\"key\":\"xxx\",\"value\":\"xxx\"}],\"create_time\":1635xx9410332,\"update_time\":163xx0332}],\"total\":1}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid host group id"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
