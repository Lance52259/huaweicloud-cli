# SIS (SIS) Error Codes

This file is the model error code table for all operations of the service SIS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SIS.0001 | 400 | Connection errors, such as connection obs errors or redis errors. | Please contact a professional engineer. |
| SIS.0003 | 400 | The token lacks user information or the delegate has been created or is inscribed with an internal error. | Please contact a professional engineer. |
| SIS.0012 | 400 | Fields are missing from the request body. | Check whether the request parameters are missing required fields. |
| SIS.0022 | 400 | The product is not available for purchase. | The product is temporarily not open for purchase, please contact a professional engineer. |
| SIS.0023 | 400 | Product purchase failed | Product purchase failed, please contact a professional engineer. |
| SIS.0024 | 400 | Do not allow update restrictions. | Check whether the request parameters are abnormal, or contact a professional engineer. |
| SIS.0031 | 400 | Request parameters are not supported. | Please check whether the request parameters are correct. |
| SIS.0032 | 400 | The JSON in the request body is invalid. | Check whether the JSON in the request body is correct.

Make sure that the value of the audio_format format set is legitimate, i.e. the format supported by Sentence Transcription API interface.
Make sure that the format of the audio to be recognized is consistent with the format of the audio_format parameters of the settings. |
| SIS.0033 | 400 | The engine response timed out. | Please contact a professional engineer. |
| SIS.0100 | 400 | Service internal error. | Please contact a professional engineer. |
| SIS.0101 | 401 | Verify the token exception. | Check whether the X-Auth-Token in the request message header is filled in correctly, whether the token request parameters are filled in correctly, whether the projectId is accurately filled in the URL, or whether the account is frozen. |
| SIS.0102 | 401 | Authentication information is missing. | Check whether the X-Auth-Token in the request message header exists. |
| SIS.0103 | 401 | Real-name authentication is missing. | Please perform real-name authentication, For more information see Introduction to real-name authentication. |
| SIS.0201 | 400 | Hot word list not found. | Check whether the request parameters are abnormal, or contact a professional engineer. |
| SIS.0203 | 400 | Some hot words are too long or illegal. | Please modify the illegal hot words based on the error message. |
| SIS.0204 | 400 | Hot words list parameter name already exists. | Please modify the name of the hot word list. |
| SIS.0205 | 400 | Hot words language is not supported. | Please modify the hot word list language. |
| SIS.0206 | 400 | Failed to save hot words. | Please contact a professional engineer. |
| SIS.0207 | 400 | Hot words content has been damaged. | Please contact a professional engineer. |
| SIS.0208 | 400 | Too many hot word vocabularies has been created. | Please delete the unwanted hot word vocabularies, and contact customer service if you need to configure more hot word lists. |
| SIS.0301 | 400 | The audio_format parameters entered do not match the model. | Please check whether the request parameters are correct. |
| SIS.0302 | 400 | Internal service exception. | Please contact a professional engineer. |
| SIS.0303 | 400 | Engine connection failed. | Please try again, or contact a professional engineer. |
| SIS.0304 | 400 | Audio wait timeout. | If the client does not send a voice for a long time, or the server does not receive the voice for more than 20 seconds, this error will occur.

Reduce the data sending interval.
Check the code for excessive sleep after sending audio.
Check whether to send an end request and whether to close the client. |
| SIS.0305 | 400 | Engine exception. | Please try again, or contact a professional engineer. |
| SIS.0306 | 400 | ASR recognize exception. | Please try again, or contact a professional engineer. |
| SIS.0307 | 400 | Task recognize exception. | Please try again, or contact a professional engineer. |
| SIS.0401 | 400 | TTS synthesis exception. | Please try again, or contact a professional engineer. |
| SIS.0402 | 400 | The 'sample_rate' parameter entered is illegal. | Please check whether the request parameters are correct. |
| SIS.0410 | 400 | The 'audio_format' parameters entered by TTS is illegal. | Please check whether the request parameters are correct. |
| SIS.0411 | 400 | The 'property' parameters entered by TTS is illegal. | Please check whether the request parameters are correct. |
| SIS.0412 | 400 | Connect to TTS CU engine timed out. | Please try again, or contact a professional engineer. |
| SIS.0413 | 400 | TTS internal service error. | Please try again, or contact a professional engineer. |
| SIS.0414 | 400 | TTS wait audio time out. | Please try again, or contact a professional engineer. |
| SIS.0415 | 400 | TTS request body invalid. | Please check whether the request body is correct. |
| SIS.0416 | 400 | Waiting for the user to send synthetic text timed out. | Please resend the text content that needs to be composited. |
| SIS.0417 | 400 | TTS engine error. | Please try again, or contact a professional engineer. |
| SIS.0418 | 400 | The current link already has a composition task. | Please do not send the Start Compositing command repeatedly. |
| SIS.0419 | 400 | Illegal ssml. | The input text contains illegal characters. |
| SIS.0504 | 400 | Lasr flash audio data is invalid. | Please check whether the audio file size meets the requirements. |
| SIS.0506 | 400 | Agent not found error. | Please check whether a proxy is configured on the network and check whether OBS is authorized in the console. |
| SIS.0507 | 400 | Lasr flash request parameter is invalid. | Pleash check obs_bucket_name or obs_object_key request parameter is empty or not. |
| SIS.0511 | 400 | Lasr flash audio data is invalid. | Please check whether the audio duration meets the requirements. |
| SIS.0512 | 400 | Lasr flash request parameter is invalid. | Please check obs_bucket_name or obs_object_key is exist or not. |
| SIS.0513 | 400 | Lasr flash request parameter is invalid. | Please check obs_object_key request parameter are correct. |
| SIS.0533 | 400 | Lasr request parameter is invalid. | Please check whether the request parameters are correct. |
| SIS.0534 | 400 | Lasr request body error. | Please check whether the request body is correct. |
| SIS.0535 | 400 | The data format of lasr is not supported. | Ensure that the value of the audio_format format set is legitimate. Recording file recognition supports correct audio formats,
Ensure that the format of the audio to be recognized is consistent with the format of the audio_format parameter set in the interface parameters. |
| SIS.0536 | 400 | The number of task submissions reached the limit. | Please try again later. |
| SIS.0537 | 400 | Audio file size is over the limit. | Try reducing the file size, such as splitting into multiples. |
| SIS.0538 | 200 | Lasr task is timed out. | Please try again. |
| SIS.0601 | 400 | Sasr or tts input parameters are not valid. | Please check whether the request parameters are correct and complete. |
| SIS.0602 | 400 | Speech format is not supported. | Please check that the submitted speech encoding format is within the supported range. |
| SIS.0604 | 400 | The size of the voice file does not meet the requirements, or the tts words exceeds the limit. | Please try reducing the size of the voice file or reducing the number of words requested, noting that the file size will increases after Base 64 encoding when submitting using an OBS link. |
| SIS.0605 | 500 | An internal error occurred on sasr or tts. | Please try again, or contact a professional engineer. |
| SIS.0608 | 400 | The URL is invalid. | Please check the URL and note that you must use the OBS link of the corresponding region. |
| SIS.0609 | 400 | Obtaining the specified URL from the OBS failed. | Please check whether OBS is public read or that delegation authorization is enabled. |
| SIS.0701 | 400 | The input audio/video/reference-text size exceeds the limit. | Please refer to the error message and API materials to reduce the audio/video/reference-text size. |
| SIS.0702 | 400 | The input parameter is invalid.

For example, the evaluation language/evaluation mode is not supported; Audio/video formats are not supported; The reference-text is invalid, etc. | Please refer to the error message and API information to change the correct input parameters. |
| SIS.30003 | 400 | Downloading audio on OBS failed. | Please check whether the audio is accessible on OBS. |
| SIS.30004 | 400 | Failed to download hot word file. | Please check whether the hot word is present. |
| SIS.30006 | 400 | Audio decoding failed. | Please check if the audio format is normal. |
| SIS.30007 | 400 | The transcription engine failed to load hot words. | Please check if the hot word is present. |
| SIS.30008 | 400 | Transcribing the engine transcription failed. | Please check the parameters or contact a professional engineer. |
| SIS.0309 | 400 | sasr audio duration exceeds the maximum. | Please note the audio duration limit, which can be up to 60 seconds for short-stream and 5 hours for continue-stream and sentence-stream. |
| SIS.0541 | 400 | Property and format do not match! | Please check whether the property and format formats are correct. |

