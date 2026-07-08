cmake_minimum_required(VERSION 3.16)

project(plasma-nm-xray VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
set(CMAKE_AUTOUIC ON)

find_package(Qt6 REQUIRED COMPONENTS Widgets DBus)
find_package(KF6CoreAddons REQUIRED)
find_package(KF6I18n REQUIRED)
find_package(KF6WidgetsAddons REQUIRED)
find_package(KF6NetworkManagerQt REQUIRED)

find_library(PLASMANM_EDITOR NAMES plasmanm_editor REQUIRED)
find_library(PLASMANM_INTERNAL NAMES plasmanm_internal REQUIRED)

if(NOT PLASMA_NM_SOURCE_DIR)
    set(PLASMA_NM_SOURCE_DIR "${CMAKE_CURRENT_SOURCE_DIR}/../.cache" CACHE PATH "Path to plasma-nm source headers")
endif()

if(NOT EXISTS "${PLASMA_NM_SOURCE_DIR}/libs/editor/vpnuiplugin.h")
    message(FATAL_ERROR
        "plasma-nm headers not found at ${PLASMA_NM_SOURCE_DIR}.\n"
        "Run: ./scripts/build-plasma-nm-xray.sh")
endif()

add_library(plasmanetworkmanagement_xrayui MODULE
    xray.cpp
    xraywidget.cpp
    xrayauth.cpp
    xraypicker.cpp
    xrayruntime.cpp
    xraywidget.ui
    xrayauth.ui
)

target_include_directories(plasmanetworkmanagement_xrayui PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}
    ${PLASMA_NM_SOURCE_DIR}/libs/editor
    ${PLASMA_NM_SOURCE_DIR}/libs/editor/widgets
)

target_link_libraries(plasmanetworkmanagement_xrayui PRIVATE
    ${PLASMANM_EDITOR}
    ${PLASMANM_INTERNAL}
    KF6::CoreAddons
    KF6::I18n
    KF6::WidgetsAddons
    KF6::NetworkManagerQt
    Qt6::Widgets
    Qt6::DBus
)

set_target_properties(plasmanetworkmanagement_xrayui PROPERTIES
    PREFIX ""
    OUTPUT_NAME plasmanetworkmanagement_xrayui
)

install(TARGETS plasmanetworkmanagement_xrayui
    DESTINATION lib64/qt6/plugins/plasma/network/vpn)
