# ListBucket

获取桶列表(包含当前项目桶和引用项目桶)

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
```

## 请求示例

```bash
hcloud eiHealth ListBucket/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    桶个数
  buckets.[N].eihealth_project_id
    string    项目编号
  buckets.[N].eihealth_project_name
    string    项目名称
  buckets.[N].type
    string    桶类型(real:项目桶,quote:引用桶)
  buckets.[N].quote_root
    boolean    是否引用桶根路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "buckets": [
    {
      "eihealth_project_id": "a1decfc3-ef88-4dd3-9c23-62d05c26b288",
      "eihealth_project_name": "test-project-01",
      "type": "real"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
