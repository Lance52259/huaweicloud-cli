# BatchCreateClusterTags

为指定集群批量添加标签。

一个集群上最多有10个标签。

此接口为幂等接口：

- 创建时，同一个集群不允许重复key，如果数据库存在就覆盖。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MRS BatchCreateClusterTags/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS BatchCreateClusterTags/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS BatchCreateClusterTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
