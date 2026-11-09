# BatchDeleteClusterTags

为指定集群批量删除标签。

一个集群上最多有10个标签。

此接口为幂等接口：

-
删除时，如果删除的标签不存在，默认处理成功，删除时不对标签字符集范围做校验。Key长度36个unicode字符，value为43个unicode字符。删除时tags结构体不能缺失，key不能为空，或者空字符串。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST 01 /v1.1/{{project_id}}/clusters/{{cluster_id}}/tags/action`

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
    required    string    body    操作标识：仅限于delete（删除）。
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

执行 `hcloud MRS BatchDeleteClusterTags/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS BatchDeleteClusterTags/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "delete",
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
hcloud MRS BatchDeleteClusterTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
