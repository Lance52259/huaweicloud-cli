# ListStructTemplate

该接口用于查询结构化模板。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/lts/struct/customtemplate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    待查询模板id,非必填，不传时返回项目下所有自定义结构化模板
```

## 请求示例

```bash
hcloud LTS ListStructTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "create_time": 1641258099551,
      "demo_fields": [
        {
          "content": "2022-01-03/14:52:28",
          "field_name": "field1",
          "index": 0,
          "is_analysis": true,
          "type": "string"
        },
        {
          "content": "this",
          "field_name": "field2",
          "index": 1,
          "is_analysis": true,
          "type": "string"
        },
        {
          "content": "log",
          "field_name": "field3",
          "index": 2,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "is",
          "field_name": "field4",
          "index": 3,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "Error",
          "field_name": "field5",
          "index": 4,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "NO",
          "field_name": "field6",
          "index": 5,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "13测试",
          "field_name": "field7",
          "index": 6,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "286",
          "field_name": "field8",
          "index": 7,
          "is_analysis": false,
          "type": "long"
        }
      ],
      "demo_label": "{}",
      "demo_log": "2022-01-03/14:52:28 this log is Error NO 13测试 286",
      "id": "43a8cc7b-b632-4c36-a65d-8150e98219f1",
      "project_id": "2a473356cca5487f8373be89xxxxxxxx",
      "rule": {
        "param": "{\"keyObject\":{\"0\":\"field1\",\"1\":\"field2\",\"2\":\"field3\",\"3\":\"field4\",\"4\":\"field5\",\"5\":\"field6\",\"6\":\"field7\",\"7\":\"field8\"},\"tokenizer\":\" \"}",
        "type": "split"
      },
      "tag_fields": [
        {
          "content": "172.16.10.69",
          "field_name": "hostIP",
          "index": 0,
          "is_analysis": true,
          "type": "string"
        }
      ],
      "template_name": "testSplit13",
      "template_type": "split"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2017",
  "error_msg": "Find struct template failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
