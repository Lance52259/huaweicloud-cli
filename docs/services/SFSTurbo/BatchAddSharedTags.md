# BatchAddSharedTags

指定共享批量添加标签。

一个共享上最多有20个标签。
一个共享上的多个标签的key不允许重复。
此接口为幂等接口：如果要添加的key在共享上已存在，则覆盖更新标签。


- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/{{share_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    共享ID
  --action
    required    string    body    操作标识，取值范围为：create。 为指定共享批量添加标签时使用create。
  --tags.[N].key
    required    string    body    标签的键。
    
    最大长度128个字符。 
    
    key不能为空，不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  --tags.[N].value
    required    string    body    标签的值。
    
    每个值最大长度255个字符，可以为空字符串。
    
    不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo BatchAddSharedTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo BatchAddSharedTags --skeleton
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
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo BatchAddSharedTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
