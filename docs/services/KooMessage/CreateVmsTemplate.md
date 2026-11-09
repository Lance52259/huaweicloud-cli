# CreateVmsTemplate

支持用户通过此接口创建智能信息基础版模板。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-basic/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --expiration_time
    required    string    body    智能信息基础版模板有效期。单位：天，必须取整，最长9999天。
  --reslist.[N].content
    required    string    body    智能信息基础版。
    - 当source=txt时，填写经过UTF-8编码的文字
    - 当source=file时，填写经过Base64编码的文件流，不须带文件格式前缀，样例："iVBORw0KGgoAAAANSUhEUgA..."，样例过长，未显示全部
    - 当source=url时，填写资源URL地址，URL长度不能超过1024个字节
    
    > - 支持文字图片，文字和图片使用#p_n#参数变量占位，n为1~100内的数字，不同类型的资源中不允许有重复的参数占位符，相同类型的资源同一参数占位符可复用。如：#p_1#已表示是文本参数占位符时，不可以同时是图片又是文本参数占位符。不能包含除模板签名外的“【】” > - 第一个文本帧，内容必须以：【签名】开始，'签名' 标识客户信息
  --reslist.[N].name
    required    string    body    智能信息基础版资源名称。
  --reslist.[N].source
    required    string    body    智能信息基础版资源来源。
    
    - txt：表示资源内容是纯文字
    - file：表示资源内容来源于文件流
    - url：表示资源内容来源于URL外链
    
    > 资源来自于文字/文件流/URL外链。
  --reslist.[N].type
    required    string    body    智能信息基础版资源类型。
    - 类型为文字填：txt
    - 类型为图片填：jpg/jpeg/png/gif
    - 类型为音频填：mp3/wav
    - 类型为视频填：3gp
  --title
    required    string    body    智能信息基础版模板主题，最大不超过20个字，若使用中文需经过UTF-8 编码，主题不能包含“【】”，否则审核会不通过。
  --tpl_name
    required    string    body    智能信息基础版模板名称。模板的别名，用来帮助记忆。最大不超过100个字，若使用中文需经过UTF-8编码。
  --callbackurl
    optional    string    body    客户系统回调URL，可用于通知对端模板审核状态信息。
    
    > 接口规格需参照定义智能信息基础版模板状态回执完成实现。
  --is_draft
    optional    integer    body    以草稿状态提交模板。
    - 0：非草稿模板
    - 1：草稿模板
  --remarks
    optional    string    body    智能信息基础版模板备注信息，用于填写对模板审核的期望或要求，最大不超过200个字。例如：希望这个模板绑定的通道类型是三网合一通道，默认优先绑定三网合一通道。
  --reslist.[N].index
    optional    string    body    智能信息基础版序号。
    
    从1开始，例如: 1-1，表示第1帧第1个元素；1-2：表示第1帧第2个元素；2-1：表示第2帧第1个元素。
    
    > - 每帧支持最多2个元素，2个元素中必须包含有文本
    > - 如果未填该字段，则每个元素独占一帧并按数组顺序排序
    > - 最多支持8帧
    > - 最多2帧同时包含2个元素
    > - index必须全部指定，或者全为空，不能重复
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreateVmsTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreateVmsTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "callbackurl": "htts://ip:port/xxx",
    "expiration_time": "90",
    "is_draft": 0,
    "remarks": "希望30分钟内完成审批",
    "reslist": [
      {
        "content": "【签名】尊敬的#p_1#你好，你#p_2#月的账单如下",
        "index": "1-1",
        "name": "文本.txt",
        "source": "txt",
        "type": "txt"
      }
    ],
    "title": "测试模板",
    "tpl_name": "测试模板"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreateVmsTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tplid
    string    智能信息基础版模板ID，用来唯一标识上传的模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tplid": "800000001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
