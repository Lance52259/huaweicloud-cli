# CreateVmsSendTask

支持用户通过此接口进行智能信息基础版任务发送。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-basic/send-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_name
    required    string    body    任务名称。
  --tpl_id
    required    string    body    智能信息基础版模板ID。
  --dync_params.[N].content_detail
    optional    string    body    智能信息基础版参数内容，填写经过utf-8编码的文字。
  --dync_params.[N].content_source
    optional    string    body    智能信息基础版参数源。
    - txt：内容源自纯文字
  --dync_params.[N].content_type
    optional    string    body    智能信息基础版参数类型。
    - txt：纯文字动参
  --dync_params.[N].param_name
    optional    string    body    智能信息基础版参数名称。
  --exdata
    optional    string    body    智能信息基础版扩展字段。
  --expiration_time
    optional    integer    body    失效时间（小时，范围是1~72小时）。
  --individual_params.[N].dync_params.[N].content_detail
    optional    string    body    智能信息基础版参数内容，填写经过utf-8编码的文字。
  --individual_params.[N].dync_params.[N].content_source
    optional    string    body    智能信息基础版参数源。txt：内容源自纯文字。
  --individual_params.[N].dync_params.[N].content_type
    optional    string    body    智能信息基础版参数类型。txt：纯文字动参。
  --individual_params.[N].dync_params.[N].param_name
    optional    string    body    智能信息基础版参数名称。
  --individual_params.[N].mobiles.[N]
    optional    array<string>    body    个性化动态参数号码列表，最多支持5000个号码。
    
    > 长度指的是单个号码的长度。
  --mobiles.[N]
    optional    array<string>    body    群发手机号码列表，最多支持5000个号码。
    
    > 长度指的是单个号码的长度。
    > mobiles和individual_params字段只能二选一。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreateVmsSendTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreateVmsSendTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dync_params": [
      {
        "content_detail": "http://abc.com/1.jpg",
        "content_source": "url",
        "content_type": "jpg",
        "param_name": "参数1"
      }
    ],
    "exdata": "自己添加的说明",
    "expiration_time": 24,
    "individual_params": [
      {
        "dync_params": [
          {
            "content_detail": "http://abc.com/1.jpg",
            "content_source": "url",
            "content_type": "jpg",
            "param_name": "参数1"
          }
        ],
        "mobiles": [
          {}
        ]
      }
    ],
    "mobiles": [
      {}
    ],
    "task_name": "test_task_name",
    "tpl_id": "600000000"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreateVmsSendTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.ret_code
    string    智能信息基础版下发结果返回码。
  data.task_id
    string    智能信息基础版下发任务批次ID。
  data.desc
    string    智能信息基础版下发描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "task_id": "8113760c-787c-4c87-82c8-1d27024fef34"
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
