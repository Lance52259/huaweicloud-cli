# CreateNewCase

创建用例

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/test-cases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_id
    optional    integer    body    用例id
  --case_info.description
    optional    string    body    用例描述信息
  --case_info.label_names.[N]
    optional    array<string>    body    标签
  --case_info.preparation
    optional    string    body    前置条件
  --case_info.rank
    optional    integer    body    用例等级（0-L0；1-L1；2-L2；3-L3；4-L4；）
  --case_info.status_code
    optional    integer    body    状态（0-新建；5-设计中；6-测试中；7-完成；）
  --case_info.steps.[N].expect_result
    optional    string    body    步骤描述
  --case_info.steps.[N].test_step
    optional    string    body    预期结果
  --case_type
    optional    integer    body    用例类型（0：常规用例；）
  --collect_log_policy
    optional    integer    body    日志采集策略（0-请求模式；1-用例模式）
  --contents.[N].conditions
    optional    object    body    若类型为202:条件指令，该字段为条件配置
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
    optional    integer    body    事务id，若不为0表示此卡片为事务；为0表示非事务
  --contents.[N].data
    optional    object    body    数据（循环、条件控制器作用的数据）
  --contents.[N].data_type
    optional    integer    body    数据指令类型（0：默认请求卡片；1：数据指令；201：循环指令；202：条件指令；301：集合点[；203：vu百分比控制器；204：吞吐量控制器；302：插件请求](tag:hws,hws_hk)）
  --contents.[N].index
    optional    integer    body    排序索引标识
  --contents.[N].is_disabled
    optional    boolean    body    是否禁用
  --contents.[N].selected_temp_name
    optional    string    body    选择的事务或者用例名称
  --directory_id
    optional    integer    body    用例所属目录id（旧版接口可不传）
  --for_loop_params.[N]
    optional    array<object>    body    旧版本逻辑控制器字段，当前已未使用
  --increase_setting.[N]
    optional    array<object>    body    梯度递增
  --link_app_list.[N]
    optional    array<integer>    body    关联全链路应用列表
  --name
    optional    string    body    用例名称
  --setup_contents.[N].conditions
    optional    object    body    若类型为202:条件指令，该字段为条件配置
  --setup_contents.[N].content.[N].content.bitrate_type
    optional    integer    body    分辨率策略
  --setup_contents.[N].content.[N].content.body_type
    optional    integer    body    body类型（0：字符串；1：form-data格式；3：x-www-form-urlencoded格式）
  --setup_contents.[N].content.[N].content.bodys.[N]
    optional    array<object>    body    bodys
  --setup_contents.[N].content.[N].content.check_end_length
    optional    object    body    TCP/UDP协议返回数据长度
  --setup_contents.[N].content.[N].content.check_end_str
    optional    object    body    TCP/UDP协议返回结束符
  --setup_contents.[N].content.[N].content.check_end_type
    optional    object    body    TCP/UDP协议返回结束类型，1：返回数据长度；2：结束符
  --setup_contents.[N].content.[N].content.connect_timeout
    optional    integer    body    超时时间
  --setup_contents.[N].content.[N].content.connect_type
    optional    integer    body    连接设置，当前版本已未使用
  --setup_contents.[N].content.[N].content.duration
    optional    integer    body    持续时间
  --setup_contents.[N].content.[N].content.flv_url
    optional    string    body    flv地址
  --setup_contents.[N].content.[N].content.headers.[N].key
    optional    string    body    键
  --setup_contents.[N].content.[N].content.headers.[N].value
    optional    string    body    值
  --setup_contents.[N].content.[N].content.http_version
    optional    string    body    HTTP版本
  --setup_contents.[N].content.[N].content.method
    optional    string    body    HTTP方法
  --setup_contents.[N].content.[N].content.name
    optional    string    body    用例名称
  --setup_contents.[N].content.[N].content.protocol_type
    optional    integer    body    协议类型（1：HTTP；2：HTTPS；3：TCP；4：UDP；7：HLS/RTMP；9：WebSocket；10：HTTP-FLV）
  --setup_contents.[N].content.[N].content.retry_delay
    optional    integer    body    HLS重试延迟时间
  --setup_contents.[N].content.[N].content.retry_time
    optional    integer    body    HLS重试次数
  --setup_contents.[N].content.[N].content.return_timeout
    optional    integer    body    响应超时
  --setup_contents.[N].content.[N].content.return_timeout_param
    optional    string    body    响应超时参数
  --setup_contents.[N].content.[N].content.rtmp_url
    optional    string    body    rtmp地址
  --setup_contents.[N].content.[N].content.url
    optional    string    body    请求地址
  --setup_contents.[N].content.[N].content_type
    optional    integer    body    用例卡片类型（1：思考时间；2：报文；3：检查点；4：变量提取）
  --setup_contents.[N].content_id
    optional    integer    body    事务id，若不为0表示此卡片为事务；为0表示非事务
  --setup_contents.[N].data
    optional    object    body    数据（循环、条件控制器作用的数据）
  --setup_contents.[N].data_type
    optional    integer    body    数据指令类型（0：默认请求卡片；1：数据指令；201：循环指令；202：条件指令；301：集合点[；203：vu百分比控制器；204：吞吐量控制器；302：插件请求](tag:hws,hws_hk)）
  --setup_contents.[N].index
    optional    integer    body    排序索引标识
  --setup_contents.[N].is_disabled
    optional    boolean    body    是否禁用
  --setup_contents.[N].selected_temp_name
    optional    string    body    选择的事务或者用例名称
  --sort
    optional    integer    body    排序字段
  --stages.[N].count
    optional    integer    body    次数模式发送总次数
  --stages.[N].current_tps
    optional    integer    body    起始tps值
  --stages.[N].current_user_num
    optional    integer    body    起始并发数
  --stages.[N].end_time
    optional    integer    body    结束时间
  --stages.[N].issue_num
    optional    integer    body    最大并发数
  --stages.[N].loop_count
    optional    integer    body    震荡/浪涌次数
  --stages.[N].max_duration
    optional    integer    body    浪涌模式下峰值持续时间
  --stages.[N].maximum
    optional    integer    body    浪涌/浪涌模式下最大并发数
  --stages.[N].minimum
    optional    integer    body    浪涌/浪涌模式下最小并发数
  --stages.[N].name
    optional    string    body    阶段名称
  --stages.[N].operate_mode
    optional    integer    body    压力阶段模式，0：时长模式；1：次数模式
  --stages.[N].peak_load_kpis.average_response_time.comparison
    optional    string    body    比较符
  --stages.[N].peak_load_kpis.average_response_time.value
    optional    integer    body    比较值
  --stages.[N].peak_load_kpis.success_rate.comparison
    optional    string    body    比较符
  --stages.[N].peak_load_kpis.success_rate.value
    optional    integer    body    比较值
  --stages.[N].pressure_mode
    optional    integer    body    压力模式，0：并发模式；1：TPS模式；2：摸高模式；3：浪涌并发模式；4：浪涌TPS模式；5：震荡并发模式；6：震荡TPS模式；7：智能摸高模式
  --stages.[N].ramp_up
    optional    integer    body    摸高模式下爬坡时长（单位：秒）
  --stages.[N].start_time
    optional    integer    body    开始时间
  --stages.[N].step_duration
    optional    integer    body    智能摸高模式下单步执行时长
  --stages.[N].step_size
    optional    integer    body    智能摸高模式下递增并发数
  --stages.[N].time
    optional    integer    body    压测时长（单位：秒）
  --stages.[N].tps_value
    optional    integer    body    TPS模式下TPS值
  --stages.[N].voltage_regulating_mode
    optional    integer    body    调压模式，0：自动调压模式；1：手动调压模式
  --status
    optional    integer    body    状态，0：已删除；1：启用；2：禁用
  --temp_id
    optional    integer    body    用例id
  --user_replicas
    optional    integer    body    执行器个数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPTS CreateNewCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS CreateNewCase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "case_id": 150,
    "case_info": {
      "description": "this is description",
      "label_names": [
        {}
      ],
      "preparation": "this is prerequisites",
      "rank": 1,
      "status_code": 0,
      "steps": [
        {
          "expect_result": "response status code 200",
          "test_step": "this is test steps"
        }
      ]
    },
    "case_type": 0,
    "collect_log_policy": 0,
    "contents": [
      {
        "conditions": {},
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
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "string"
      }
    ],
    "directory_id": 0,
    "for_loop_params": [
      {}
    ],
    "increase_setting": [
      {}
    ],
    "link_app_list": [
      {}
    ],
    "name": "1",
    "setup_contents": [
      {
        "conditions": {},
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
        "index": 0,
        "is_disabled": true,
        "selected_temp_name": "string"
      }
    ],
    "sort": 0,
    "stages": [
      {
        "count": 1,
        "current_tps": 1,
        "current_user_num": 10,
        "end_time": 0,
        "issue_num": 10,
        "loop_count": 2,
        "max_duration": 30,
        "maximum": 3,
        "minimum": 1,
        "name": "Stage-f1u1",
        "operate_mode": 0,
        "peak_load_kpis": {
          "average_response_time": {
            "comparison": "\u003c=",
            "value": 60000
          },
          "success_rate": {
            "comparison": "\u003c=",
            "value": 60000
          }
        },
        "pressure_mode": 0,
        "ramp_up": 30,
        "start_time": 0,
        "step_duration": 30,
        "step_size": 1,
        "time": 60,
        "tps_value": 1,
        "voltage_regulating_mode": 0
      }
    ],
    "status": 1,
    "temp_id": 0,
    "user_replicas": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPTS CreateNewCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  json.test_case_id
    integer    用例id
  message
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": "string",
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
