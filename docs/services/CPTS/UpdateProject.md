# UpdateProject

修改工程

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --id
    required    integer    body    工程id
  --name
    required    string    body    工程名称
  --description
    optional    string    body    工程描述
  --external_params
    optional    object    body    扩展参数
  --source
    optional    integer    body    来源（0-PerfTest；2-CloudTest）
  --variables_no_file.[N]
    optional    array<string>    body    导入工程时，缺失的存在于变量文件中的变量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPTS UpdateProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS UpdateProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "external_params": {},
    "id": 1,
    "name": "ProjectTest",
    "source": 0,
    "variables_no_file": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPTS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
