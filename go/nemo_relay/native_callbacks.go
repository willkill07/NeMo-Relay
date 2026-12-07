// SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package nemo_relay

var (
	nativeGoCodecDecodeTrampoline                    nativeCallback
	nativeGoCodecEncodeTrampoline                    nativeCallback
	nativeGoCodecResponseDecodeTrampoline            nativeCallback
	nativeGoConditionalMiddlewareGuardrailTrampoline nativeCallback
	nativeGoEventMetadataInjectorTrampoline          nativeCallback
	nativeGoEventSanitizeTrampoline                  nativeCallback
	nativeGoEventSubscriberTrampoline                nativeCallback
	nativeGoFreeTrampoline                           nativeCallback
	nativeGoLlmConditionalTrampoline                 nativeCallback
	nativeGoLlmExecInterceptTrampoline               nativeCallback
	nativeGoLlmExecTrampoline                        nativeCallback
	nativeGoLlmRequestInterceptTrampoline            nativeCallback
	nativeGoLlmRequestTrampoline                     nativeCallback
	nativeGoLlmResponseTrampoline                    nativeCallback
	nativeGoLlmStreamExecTrampoline                  nativeCallback
	nativeGoLlmStreamInterceptTrampoline             nativeCallback
	nativeGoPluginRegisterTrampoline                 nativeCallback
	nativeGoPluginValidateTrampoline                 nativeCallback
	nativeGoSourceCancelTrampoline                   nativeCallback
	nativeGoSourceCloseTrampoline                    nativeCallback
	nativeGoSourceFreeTrampoline                     nativeCallback
	nativeGoSourceReadTrampoline                     nativeCallback
	nativeGoStreamCollectorTrampoline                nativeCallback
	nativeGoStreamFinalizerTrampoline                nativeCallback
	nativeGoToolConditionalTrampoline                nativeCallback
	nativeGoToolExecInterceptTrampoline              nativeCallback
	nativeGoToolExecTrampoline                       nativeCallback
	nativeGoToolSanitizeTrampoline                   nativeCallback
)

func initializeNativeCallbacks() {
	nativeGoCodecDecodeTrampoline = newNativeCallback(goCodecDecodeTrampoline)
	nativeGoCodecEncodeTrampoline = newNativeCallback(goCodecEncodeTrampoline)
	nativeGoCodecResponseDecodeTrampoline = newNativeCallback(goCodecResponseDecodeTrampoline)
	nativeGoConditionalMiddlewareGuardrailTrampoline = newNativeCallback(goConditionalMiddlewareGuardrailTrampoline)
	nativeGoEventMetadataInjectorTrampoline = newNativeCallback(goEventMetadataInjectorTrampoline)
	nativeGoEventSanitizeTrampoline = newNativeCallback(goEventSanitizeTrampoline)
	nativeGoEventSubscriberTrampoline = newNativeCallback(goEventSubscriberTrampoline)
	nativeGoFreeTrampoline = newNativeCallback(goFreeTrampoline)
	nativeGoLlmConditionalTrampoline = newNativeCallback(goLlmConditionalTrampoline)
	nativeGoLlmExecInterceptTrampoline = newNativeCallback(goLlmExecInterceptTrampoline)
	nativeGoLlmExecTrampoline = newNativeCallback(goLlmExecTrampoline)
	nativeGoLlmRequestInterceptTrampoline = newNativeCallback(goLlmRequestInterceptTrampoline)
	nativeGoLlmRequestTrampoline = newNativeCallback(goLlmRequestTrampoline)
	nativeGoLlmResponseTrampoline = newNativeCallback(goLlmResponseTrampoline)
	nativeGoLlmStreamExecTrampoline = newNativeCallback(goLlmStreamExecTrampoline)
	nativeGoLlmStreamInterceptTrampoline = newNativeCallback(goLlmStreamInterceptTrampoline)
	nativeGoPluginRegisterTrampoline = newNativeCallback(goPluginRegisterTrampoline)
	nativeGoPluginValidateTrampoline = newNativeCallback(goPluginValidateTrampoline)
	nativeGoSourceCancelTrampoline = newNativeCallback(goSourceCancelTrampoline)
	nativeGoSourceCloseTrampoline = newNativeCallback(goSourceCloseTrampoline)
	nativeGoSourceFreeTrampoline = newNativeCallback(goSourceFreeTrampoline)
	nativeGoSourceReadTrampoline = newNativeCallback(goSourceReadTrampoline)
	nativeGoStreamCollectorTrampoline = newNativeCallback(goStreamCollectorTrampoline)
	nativeGoStreamFinalizerTrampoline = newNativeCallback(goStreamFinalizerTrampoline)
	nativeGoToolConditionalTrampoline = newNativeCallback(goToolConditionalTrampoline)
	nativeGoToolExecInterceptTrampoline = newNativeCallback(goToolExecInterceptTrampoline)
	nativeGoToolExecTrampoline = newNativeCallback(goToolExecTrampoline)
	nativeGoToolSanitizeTrampoline = newNativeCallback(goToolSanitizeTrampoline)
}
