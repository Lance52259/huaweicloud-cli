# UpdateTemp

修改事务

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    事务id
  --id
    required    integer    body    事务id
  --name
    required    string    body    事务名称
  --project_id
    required    integer    body    工程id
  --contents.[N].content.[N].content.bitrate_type
    optional    integer    body    分辨率策略
  --contents.[N].content.[N].content.body_type
    optional    integer    body    body类型（0：字符串；1：form-data格式；3：x-www-form-urlencoded格式）
  --contents.[N].content.[N].content.bodys.[N]
    optional    array<object>    body    bodys
  --contents.[N].content.[N].content.check_end_length
    optional    object    body    TCP/UDP协议返回数据长度
  --contents.[N].content.[N].content.check_end_str
    optional    object    body    TCP/UDP协议返回结束符
  --contents.[N].content.[N].content.check_end_type
    optional    object    body    TCP/UDP协议返回结束类型，1：返回数据长度；2：结束符
  --contents.[N].content.[N].content.connect_timeout
    optional    integer    body    超时时间
  --contents.[N].content.[N].content.connect_type
    optional    integer    body    连接设置，当前版本已未使用
  --contents.[N].content.[N].content.duration
    optional    integer    body    持续时间
  --contents.[N].content.[N].content.flv_url
    optional    string    body    flv地址
  --contents.[N].content.[N].content.headers.[N].key
    optional    string    body    键
  --contents.[N].content.[N].content.headers.[N].value
    optional    string    body    值
  --contents.[N].content.[N].content.http_version
    optional    string    body    HTTP版本
  --contents.[N].content.[N].content.method
    optional    string    body    HTTP方法
  --contents.[N].content.[N].content.name
    optional    string    body    用例名称
  --contents.[N].content.[N].content.protocol_type
    optional    integer    body    协议类型（1：HTTP；2：HTTPS；3：TCP；4：UDP；7：HLS/RTMP；9：WebSocket；10：HTTP-FLV）
  --contents.[N].content.[N].content.retry_delay
    optional    integer    body    HLS重试延迟时间
  --contents.[N].content.[N].content.retry_time
    optional    integer    body    HLS重试次数
  --contents.[N].content.[N].content.return_timeout
    optional    integer    body    响应超时
  --contents.[N].content.[N].content.return_timeout_param
    optional    string    body    响应超时参数
  --contents.[N].content.[N].content.rtmp_url
    optional    string    body    rtmp地址
  --contents.[N].content.[N].content.url
    optional    string    body    请求地址
  --contents.[N].content.[N].content_type
    optional    integer    body    用例卡片类型（1：思考时间；2：报文；3：检查点；4：变量提取）
  --contents.[N].content_id
    optional    integer    body    报文id或者事务id或者插件id
  --contents.[N].data
    optional    object    body    数据指令内容
  --contents.[N].data_type
    optional    integer    body    数据指令类型（0：默认请求卡片；1：数据指令；201：循环指令；202：条件指令；301：集合点[；203：vu百分比控制器；204：吞吐量控制器；302：插件请求](tag:hws,hws_hk)）
  --contents.[N].index
    optional    integer    body    索引
  --description
    optional    string    body    描述信息
  --enable_pre
    optional    boolean    body    是否启用预置事务，当前版本已未使用
  --for_loop_params.[N]
    optional    array<object>    body    旧版本逻辑控制器字段，当前已未使用
  --temp_type
    optional    integer    body    事务类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPTS UpdateTemp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS UpdateTemp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "contents": [
      {
        "content": [
          {
            "content": {
              "bitrate_type": 0,
              "body_type": 0,
              "bodys": [
                {}
              ],
              "check_end_length": {},
              "check_end_str": {},
              "check_end_type": {},
              "connect_timeout": 5000,
              "connect_type": 1,
              "duration": 0,
              "flv_url": "string",
              "headers": [
                {
                  "key": "Content-Type",
                  "value": "application/json"
                }
              ],
              "http_version": "HTTP/1.1",
              "method": "GET",
              "name": "Msg-fe27",
              "protocol_type": 1,
              "retry_delay": 0,
              "retry_time": 0,
              "return_timeout": 5000,
              "return_timeout_param": "string",
              "rtmp_url": "string",
              "url": "http://1.1.1.1"
            },
            "content_type": 2
          }
        ],
        "content_id": 0,
        "data": {},
        "data_type": 0,
        "index": 0
      }
    ],
    "description": "string",
    "enable_pre": false,
    "for_loop_params": [
      {}
    ],
    "id": 1,
    "name": "testTemp",
    "project_id": 1,
    "temp_type": 0
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPTS UpdateTemp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
