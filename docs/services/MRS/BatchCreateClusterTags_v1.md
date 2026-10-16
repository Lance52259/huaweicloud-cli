# BatchCreateClusterTags

为指定集群批量添加标签。

一个集群上最多有10个标签。

此接口为幂等接口：

- 创建时，同一个集群不允许重复key，如果数据库存在就覆盖。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --action
    required    string    body    操作标识：仅限于create（创建）。
  --tags.[N].key
    required    string    body    键。
    - 最大长度36个unicode字符，不能为空字符串。
    
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    
    - 同一资源的key值不能重复。
  --tags.[N].value
    required    string    body    值。
    - 最大长度43个unicode字符，可以为空字符串。
    
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
```

## 请求示例

1. 执行 `hcloud MRS BatchCreateClusterTags/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS BatchCreateClusterTags/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS BatchCreateClusterTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
